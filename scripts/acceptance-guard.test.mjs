import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { describe, it } from "node:test";
import url from "node:url";

const scriptPath = path.resolve(path.dirname(url.fileURLToPath(import.meta.url)), "acceptance-guard.mjs");

function runGuard(body, env = {}) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "acceptance-guard-test-"));
  const file = path.join(dir, "pr.md");
  fs.writeFileSync(file, body, "utf8");
  try {
    return spawnSync(process.execPath, [scriptPath, "--pr-body-file", file], {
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

  it("rejects an artifact placed outside Evidence line", () => {
    const body = [
      "## User Path",
      "- User: admin",
      "- Path: open https://example.com",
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

  it("accepts a URL in Evidence", () => {
    const body = [
      "## User Path",
      "- User: infra",
      "- Path: CI run",
      "- Evidence: https://example.com/runs/1",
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
});
