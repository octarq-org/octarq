import fs from "node:fs";
import path from "node:path";
import { beforeEach, describe, expect, it } from "vitest";
import { auditRouteContract, resetRouteContractErrors } from "./routeContract";

function docFiles(): string[] {
  const root = path.resolve(process.cwd(), "../server/plugins");
  const files: string[] = [];
  for (const plugin of fs.readdirSync(root)) {
    const docs = path.join(root, plugin, "docs");
    if (!fs.existsSync(docs)) continue;
    for (const name of fs.readdirSync(docs)) {
      if (!name.endsWith(".mdx") && !name.endsWith(".md")) continue;
      if (name.includes(".zh.")) continue;
      files.push(path.join(docs, name));
    }
  }
  return files;
}

function docRoutes(raw: string): string[] {
  const match = /^---\n([\s\S]*?)\n---/.exec(raw);
  if (!match) return [];
  const lines = match[1].split("\n");
  const start = lines.findIndex((line) => /^routes:/.test(line));
  if (start === -1) return [];
  const routes: string[] = [];
  for (const line of lines.slice(start + 1)) {
    const item = /^\s+-\s+(.+)$/.exec(line);
    if (!item) break;
    routes.push(item[1].trim());
  }
  return routes;
}

beforeEach(() => {
  resetRouteContractErrors();
});

describe("help docs route contract", () => {
  it("maps every documented route to a registered route", () => {
    const docs = docFiles().map((file) => ({
      slug: path.basename(file).replace(/\.(mdx|md)$/, ""),
      routeKeys: docRoutes(fs.readFileSync(file, "utf8")),
    }));
    expect(docs.some((doc) => doc.routeKeys.length > 0)).toBe(true);
    expect(auditRouteContract({ docs })).toEqual([]);
  });
});
