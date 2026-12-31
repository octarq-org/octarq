import fs from "node:fs";
import path from "node:path";
import url from "node:url";
import process from "node:process";

const root = path.resolve(path.dirname(url.fileURLToPath(import.meta.url)), "..");
const productFile = "PRODUCT.md";
const productPath = path.join(root, productFile);
const LABELS = ["Entry criteria", "Success state", "Failure state", "Exit criteria", "Evidence"];
const COMMAND = /^(cd|go|pnpm|node|bash|sh|make|curl)\b/;
const PATH_HEADING = /^#{2,4}\s+\d+\.\s+\S/;
const SIBLING_REPO = /^octarq(-pro|-plugins)?$/;
const QUOTED_COPY = /["“][^"”\n]{2,}["”]/;
const ARTIFACT = /!\[[^\]]*\]\([^)]+\)/;
const CODE_BLOCK = /```[^\n`]*\n([\s\S]*?)```/g;
const STATUS_CODE = /\b[45]\d\d\b/;

const errors = [];

function fail(file, line, message) {
  errors.push(message);
  if (process.env.GITHUB_ACTIONS === "true") {
    const where = line ? `file=${file},line=${line}` : `file=${file}`;
    console.error(`::error ${where}::${message}`);
  } else if (line) {
    console.error(`${file}:${line}: ${message}`);
  } else {
    console.error(`${file}: ${message}`);
  }
}

function packageScripts(dir) {
  const file = path.join(dir, "package.json");
  if (!fs.existsSync(file)) return null;
  try {
    const parsed = JSON.parse(fs.readFileSync(file, "utf8"));
    return parsed.scripts ?? {};
  } catch {
    return null;
  }
}

function looksLikePath(arg) {
  return arg.includes("/") || /\.(tsx?|jsx?|mjs|go|json|spec\.[a-z]+)$/.test(arg);
}

function checkPathArgs(span, args, cwd, line) {
  for (const arg of args) {
    if (!arg || arg.startsWith("-") || arg.startsWith("/")) continue;
    if (!looksLikePath(arg)) continue;
    if (!fs.existsSync(path.resolve(cwd, arg))) {
      fail(productFile, line, `Evidence "${span}" references "${arg}", which does not exist.`);
    }
  }
}

function resolvePnpm(span, args, cwd, line) {
  const name = args[0];
  if (!name) {
    fail(productFile, line, `Evidence "${span}" names no pnpm script.`);
    return;
  }
  if (name === "exec") {
    checkPathArgs(span, args.slice(2), cwd, line);
    return;
  }
  const scripts = packageScripts(cwd);
  const where = path.relative(root, cwd) || ".";
  if (!scripts) {
    fail(productFile, line, `Evidence "${span}" runs pnpm in ${where}, which has no package.json scripts.`);
    return;
  }
  if (!Object.prototype.hasOwnProperty.call(scripts, name)) {
    fail(productFile, line, `Evidence "${span}" runs pnpm script "${name}", which ${where}/package.json does not define.`);
    return;
  }
  checkPathArgs(span, args.slice(1), cwd, line);
}

function resolveGo(span, args, cwd, line) {
  for (const arg of args) {
    if (!arg.startsWith("./")) continue;
    const rel = arg.replace(/^\.\//, "").replace(/\.\.\.$/, "");
    const target = rel === "" ? cwd : path.join(cwd, rel);
    if (!fs.existsSync(target)) {
      fail(productFile, line, `Evidence "${span}" references package "${arg}", which does not exist.`);
    }
  }
}

function resolveScript(span, command, args, cwd, line) {
  const script = args.find((arg) => !arg.startsWith("-"));
  if (!script) {
    fail(productFile, line, `Evidence "${span}" runs ${command} without a script path.`);
    return;
  }
  if (!fs.existsSync(path.resolve(cwd, script))) {
    fail(productFile, line, `Evidence "${span}" runs ${command} ${script}, which does not exist.`);
  }
}

function resolveMake(span, args, cwd, line) {
  const makefile = path.join(cwd, "Makefile");
  if (!fs.existsSync(makefile)) {
    fail(productFile, line, `Evidence "${span}" runs make in a directory with no Makefile.`);
    return;
  }
  const target = args.find((arg) => !arg.startsWith("-"));
  if (!target) return;
  const defined = fs
    .readFileSync(makefile, "utf8")
    .split(/\r?\n/)
    .some((entry) => {
      const text = entry.trimStart();
      return text.startsWith(target) && text.slice(target.length).trimStart().startsWith(":");
    });
  if (!defined) {
    fail(productFile, line, `Evidence "${span}" runs make target "${target}", which the Makefile does not define.`);
  }
}

function resolveCommand(span, line) {
  let cwd = root;
  for (const segment of span.split(/\s*(?:&&|;)\s*/).filter(Boolean)) {
    const words = segment.trim().split(/\s+/).filter(Boolean);
    while (words.length > 0 && /^[A-Za-z_][A-Za-z0-9_]*=/.test(words[0])) words.shift();
    if (words.length === 0) continue;
    const [command, ...args] = words;
    if (command === "cd") {
      if (!args[0]) {
        fail(productFile, line, `Evidence "${span}" runs cd without a directory.`);
        continue;
      }
      const next = path.resolve(cwd, args[0]);
      if (!fs.existsSync(next) || !fs.statSync(next).isDirectory()) {
        fail(productFile, line, `Evidence "${span}" runs cd ${args[0]}, which is not a directory.`);
      }
      cwd = next;
      continue;
    }
    if (command === "pnpm") {
      resolvePnpm(span, args, cwd, line);
      continue;
    }
    if (command === "go") {
      resolveGo(span, args, cwd, line);
      continue;
    }
    if (command === "node" || command === "bash" || command === "sh") {
      resolveScript(span, command, args, cwd, line);
      continue;
    }
    if (command === "make") {
      resolveMake(span, args, cwd, line);
    }
  }
}

function checkProduct() {
  if (!fs.existsSync(productPath)) {
    fail(productFile, 0, "PRODUCT.md is missing. The five-line acceptance anchor is required.");
    return;
  }
  const lines = fs.readFileSync(productPath, "utf8").split(/\r?\n/);
  const headings = [];
  lines.forEach((line, index) => {
    if (/^#{1,6}\s/.test(line)) headings.push(index);
  });
  const pathSections = headings.filter((index) => PATH_HEADING.test(lines[index]));
  if (pathSections.length === 0) {
    fail(productFile, 1, "PRODUCT.md has no numbered path sections (## <n>. <path>).");
    return;
  }
  for (const start of pathSections) {
    const end = headings.find((index) => index > start) ?? lines.length;
    const block = lines.slice(start, end);
    const title = lines[start].replace(/^#{2,4}\s+/, "").trim();
    const fields = {};
    for (const label of LABELS) {
      const pattern = new RegExp(`^\\s*[-*]\\s+\\*\\*${label}\\*\\*\\s*:?\\s*(.*)$`, "i");
      const offset = block.findIndex((line) => pattern.test(line));
      if (offset === -1) {
        fail(productFile, start + 1, `Path "${title}" is missing the **${label}** line.`);
        continue;
      }
      fields[label] = { line: start + offset + 1, text: block[offset].match(pattern)[1].trim() };
    }

    const failure = fields["Failure state"];
    if (failure) {
      if (!QUOTED_COPY.test(failure.text)) {
        fail(productFile, failure.line, `Path "${title}" Failure state quotes no user-visible copy.`);
      }
      if (STATUS_CODE.test(failure.text)) {
        fail(productFile, failure.line, `Path "${title}" Failure state shows a raw HTTP status code.`);
      }
    }

    const evidence = fields.Evidence;
    if (evidence) {
      const spans = [...evidence.text.matchAll(/`([^`\n]+)`/g)].map((match) => match[1].trim());
      let external = false;
      let commands = 0;
      for (const span of spans) {
        if (SIBLING_REPO.test(span)) {
          external = true;
          continue;
        }
        if (!COMMAND.test(span)) continue;
        commands++;
        if (external) {
          external = false;
          continue;
        }
        resolveCommand(span, evidence.line);
      }
      if (commands === 0) {
        fail(productFile, evidence.line, `Path "${title}" Evidence line has no runnable command in backticks.`);
      }
    }
  }
}

function checkPullRequest(body) {
  const lines = body.split(/\r?\n/);
  const start = lines.findIndex((line) => /^#{2,3}\s+User Path\b/i.test(line));
  if (start === -1) {
    fail("PR description", 0, 'Missing the "## User Path" section. Copy the section from the pull request template.');
    return;
  }
  let end = lines.length;
  for (let i = start + 1; i < lines.length; i++) {
    if (/^#{1,2}\s/.test(lines[i])) {
      end = i;
      break;
    }
  }
  const section = lines.slice(start + 1, end);

  for (const label of ["User", "Path", "Evidence"]) {
    const pattern = new RegExp(`^\\s*[-*]\\s+(?:\\*\\*)?${label}(?:\\*\\*)?\\s*:\\s*(.*)$`, "i");
    const hit = section.find((line) => pattern.test(line));
    if (!hit) {
      fail("PR description", 0, `The "## User Path" section is missing the "${label}:" line.`);
      continue;
    }
    const value = hit.match(pattern)[1].trim();
    if (value === "") {
      fail("PR description", 0, `The "## User Path" section leaves "${label}:" empty.`);
      continue;
    }
    if (value.includes("___")) {
      fail("PR description", 0, `The "## User Path" section still shows the ___ placeholder in "${label}:".`);
    }
  }

  const evidencePattern = /^\s*[-*]\s+(?:\*\*)?Evidence(?:\*\*)?\s*:\s*(.*)$/i;
  const fieldPattern = /^\s*[-*]\s+(?:\*\*)?(User|Path|Evidence|Cut or deferred by this change)(?:\*\*)?\s*:/i;
  const evidenceIndex = section.findIndex((line) => evidencePattern.test(line));
  if (evidenceIndex !== -1) {
    const evidenceLines = [section[evidenceIndex].match(evidencePattern)[1].trim()];
    for (let i = evidenceIndex + 1; i < section.length; i++) {
      if (fieldPattern.test(section[i])) break;
      evidenceLines.push(section[i]);
    }
    const evidenceText = evidenceLines.join("\n");
    const spans = [...evidenceText.matchAll(/`([^`\n]+)`/g)].map((match) => match[1].trim());
    const hasRunnableOrFile = spans.some(
      (span) => COMMAND.test(span) || (span !== "" && fs.existsSync(path.resolve(root, span))),
    );
    const hasNonEmptyCodeBlock = [...evidenceText.matchAll(CODE_BLOCK)].some((match) => /\S/.test(match[1]));
    if (!ARTIFACT.test(evidenceText) && !hasNonEmptyCodeBlock && !hasRunnableOrFile) {
      fail(
        "PR description",
        0,
        'The "Evidence:" line carries no valid artifact: add a runnable command, an existing file path, an image, or a non-empty code block.',
      );
    }
  }
}

function readBodyFromArgs(argv) {
  let file = null;
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--pr-body-file") {
      file = argv[i + 1];
      i++;
    } else if (arg.startsWith("--pr-body-file=")) {
      file = arg.slice("--pr-body-file=".length);
    } else {
      console.error(`Unknown argument: ${arg}`);
      process.exit(2);
    }
  }
  if (file === undefined || file === null || file === "") {
    console.error("--pr-body-file needs a path.");
    process.exit(2);
  }
  return file;
}

function parseLabels(raw) {
  if (!raw) return [];
  try {
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed.filter((label) => typeof label === "string") : [];
  } catch {
    return [];
  }
}

const argv = process.argv.slice(2);
const prBodyFile = argv.length > 0 ? readBodyFromArgs(argv) : null;

checkProduct();

const eventName = process.env.EVENT_NAME ?? "";
const labels = parseLabels(process.env.PR_LABELS ?? "");

let body = null;
if (prBodyFile) {
  body = fs.readFileSync(prBodyFile, "utf8");
} else if (eventName === "pull_request") {
  body = process.env.PR_BODY ?? "";
}

if (body !== null) {
  const isBot = process.env.PR_AUTHOR_TYPE === "Bot";
  const isChangesetRelease = (process.env.PR_HEAD_REF ?? "").startsWith("changeset-release/");
  if (isChangesetRelease && isBot) {
    console.log("PR head branch is a changeset release branch authored by a bot. Evidence check skipped.");
  } else if (labels.includes("evidence-exempt")) {
    const message =
      "The PR carries the evidence-exempt label. Label only records exemption; the reviewer must verify the reason manually during review.";
    if (process.env.GITHUB_ACTIONS === "true") {
      console.log(`::warning title=Evidence gate exempted::${message}`);
    } else {
      console.log(message);
    }
  } else {
    checkPullRequest(body);
  }
}

if (errors.length > 0) {
  console.error(`Acceptance guard failed with ${errors.length} violation(s). See docs/ACCEPTANCE-GUARD.md.`);
  process.exit(1);
}

console.log("Acceptance guard passed: PRODUCT.md five-line criteria and PR evidence are valid.");
