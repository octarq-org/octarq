import { execFileSync } from "node:child_process";
import process from "node:process";

function git(args) {
  return execFileSync("git", args, { encoding: "utf8" }).trim();
}

const baseInput = process.env.CHANGESET_BASE || process.env.GITHUB_BASE_REF;
if (!baseInput) {
  console.log("No base ref set. Nothing to compare.");
  process.exit(0);
}

const base = baseInput.startsWith("origin/") ? baseInput : `origin/${baseInput}`;
let changed;
try {
  changed = git(["diff", "--name-only", `${base}...HEAD`])
    .split("\n")
    .filter(Boolean);
} catch {
  console.error(`Cannot diff against ${base}. Fetch it first.`);
  process.exit(2);
}

const packageChanges = changed.filter(
  (file) => file.startsWith("packages/") && !file.endsWith(".md"),
);
const changesets = changed.filter(
  (file) =>
    /^\.changeset\/[^/]+\.md$/.test(file) && file !== ".changeset/README.md",
);

if (packageChanges.length === 0) {
  console.log("No published package changes.");
  process.exit(0);
}

if (changesets.length > 0) {
  console.log(`Changeset found: ${changesets.join(", ")}`);
  process.exit(0);
}

console.error("packages/ changed without a changeset. Add .changeset/<name>.md.");
for (const file of packageChanges.slice(0, 20)) console.error(`  ${file}`);
process.exit(1);
