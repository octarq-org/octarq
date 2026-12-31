import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { describe, it } from "node:test";
import url from "node:url";

const scriptPath = path.resolve(path.dirname(url.fileURLToPath(import.meta.url)), "acceptance-guard.mjs");

function runGuard(body, env = {}, cwd) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "acceptance-guard-test-"));
  const file = path.join(dir, "pr.md");
  fs.writeFileSync(file, body, "utf8");
  try {
    return spawnSync(process.execPath, [scriptPath, "--pr-body-file", file], {
      cwd,
      env: { ...process.env, EVENT_NAME: "pull_request", ...env },
      encoding: "utf8",
    });
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

describe("acceptance-guard PR exemptions and evidence rules", () => {
  it("does not exempt changeset-release branch when author is not Bot", () => {
    const res = runGuard("no user path here", {
      PR_HEAD_REF: "changeset-release/main",
      PR_AUTHOR_TYPE: "User",
    });
    assert.equal(res.status, 1);
    assert.match(res.stderr, /Missing the "## User Path" section/);
  });

  it("does not exempt non-changeset Bot PRs", () => {
    const res = runGuard("no user path here", {
      PR_HEAD_REF: "dependabot/npm_and_yarn/foo",
      PR_AUTHOR_TYPE: "Bot",
    });
    assert.equal(res.status, 1);
    assert.match(res.stderr, /Missing the "## User Path" section/);
  });

  it("exempts changeset-release branch when author is Bot", () => {
    const res = runGuard("no user path here", {
      PR_HEAD_REF: "changeset-release/main",
      PR_AUTHOR_TYPE: "Bot",
    });
    assert.equal(res.status, 0);
    assert.match(res.stdout, /changeset release branch authored by a bot/);
  });

  it("rejects a single bare backtick token in Evidence", () => {
    const body = [
      "## User Path",
      "- User: admin",
      "- Path: open dashboard",
      "- Evidence: `x`",
    ].join("\n");
    const res = runGuard(body);
    assert.equal(res.status, 1);
    assert.match(res.stderr, /carries no valid artifact/);
  });

  it("rejects URL-only Evidence", () => {
    const body = [
      "## User Path",
      "- User: infra",
      "- Path: CI run",
      "- Evidence: https://example.com/runs/1",
    ].join("\n");
    const res = runGuard(body);
    assert.equal(res.status, 1);
    assert.match(res.stderr, /carries no valid artifact/);
  });

  it("rejects empty code blocks in Evidence", () => {
    const emptyBlock = [
      "## User Path",
      "- User: admin",
      "- Path: check output",
      "- Evidence: see below",
      "```",
      "   ",
      "```",
    ].join("\n");
    const res1 = runGuard(emptyBlock);
    assert.equal(res1.status, 1);
    assert.match(res1.stderr, /carries no valid artifact/);

    const infoOnly = [
      "## User Path",
      "- User: admin",
      "- Path: check output",
      "- Evidence: see below",
      "```bash",
      "```",
    ].join("\n");
    const res2 = runGuard(infoOnly);
    assert.equal(res2.status, 1);
    assert.match(res2.stderr, /carries no valid artifact/);
  });

  it("accepts a non-empty code block in Evidence", () => {
    const body = [
      "## User Path",
      "- User: admin",
      "- Path: check output",
      "- Evidence: see below",
      "```",
      "PASS: ok",
      "```",
    ].join("\n");
    const res = runGuard(body);
    assert.equal(res.status, 0);
  });

  it("accepts a markdown image in Evidence", () => {
    const body = [
      "## User Path",
      "- User: admin",
      "- Path: check UI",
      "- Evidence: ![screen](https://example.com/screen.png)",
    ].join("\n");
    const res = runGuard(body);
    assert.equal(res.status, 0);
  });

  it("rejects an artifact placed outside Evidence line", () => {
    const body = [
      "## User Path",
      "- User: admin",
      "- Path: ![screen](https://example.com/screen.png)",
      "- Evidence: checked manually",
    ].join("\n");
    const res = runGuard(body);
    assert.equal(res.status, 1);
    assert.match(res.stderr, /carries no valid artifact/);
  });

  it("accepts a runnable command in Evidence", () => {
    const body = [
      "## User Path",
      "- User: admin",
      "- Path: run acceptance check",
      "- Evidence: `pnpm check:acceptance`",
    ].join("\n");
    const res = runGuard(body);
    assert.equal(res.status, 0);
  });

  it("accepts an existing file path in Evidence", () => {
    const body = [
      "## User Path",
      "- User: admin",
      "- Path: verify docs",
      "- Evidence: `PRODUCT.md`",
    ].join("\n");
    const res = runGuard(body);
    assert.equal(res.status, 0);
  });

  it("accepts a curl command in Evidence", () => {
    const body = [
      "## User Path",
      "- User: admin",
      "- Path: probe endpoint",
      "- Evidence: `curl -fsS https://example.com/health`",
    ].join("\n");
    const res = runGuard(body);
    assert.equal(res.status, 0);
  });

  it("warns clearly on evidence-exempt label", () => {
    const res = runGuard("no user path here", {
      PR_LABELS: JSON.stringify(["evidence-exempt"]),
    });
    assert.equal(res.status, 0);
    assert.match(res.stdout, /Label only records exemption; the reviewer must verify the reason manually/);
  });

  it("resets external flag after skipping only the next command span", () => {
    const tempRoot = fs.mkdtempSync(path.join(os.tmpdir(), "acceptance-guard-repo-"));
    const tempScripts = path.join(tempRoot, "scripts");
    fs.mkdirSync(tempScripts, { recursive: true });
    const tempGuard = path.join(tempScripts, "acceptance-guard.mjs");
    fs.copyFileSync(scriptPath, tempGuard);
    const product = [
      "## 1. Test path",
      "- **Entry criteria**: signed in",
      "- **Success state**: done",
      "- **Failure state**: shows \"Something went wrong\"",
      "- **Exit criteria**: stays on page",
      "- **Evidence**: `octarq-pro` `node nonexistent-external.mjs`; `node missing-local.mjs`",
      "",
    ].join("\n");
    fs.writeFileSync(path.join(tempRoot, "PRODUCT.md"), product, "utf8");
    try {
      const res = spawnSync(process.execPath, [tempGuard], {
        env: { ...process.env, EVENT_NAME: "push" },
        encoding: "utf8",
      });
      assert.equal(res.status, 1);
      assert.match(res.stderr, /missing-local\.mjs/);
      assert.doesNotMatch(res.stderr, /nonexistent-external\.mjs/);
    } finally {
      fs.rmSync(tempRoot, { recursive: true, force: true });
    }
  });
});
