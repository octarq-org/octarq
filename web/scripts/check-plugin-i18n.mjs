import fs from "node:fs";
import path from "node:path";
import * as ts from "typescript";

const webDir = path.resolve(path.dirname(new URL(import.meta.url).pathname), "..");
const i18nDir = path.join(webDir, "src/i18n");

function loadExports(filePath) {
  const source = fs.readFileSync(filePath, "utf8");
  const { outputText } = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  });
  const exports = {};
  const module = { exports };
  new Function("exports", "module", "require", outputText)(
    exports,
    module,
    () => ({}),
  );
  return module.exports;
}

function nestedKeys(value, prefix = "") {
  const keys = [];
  for (const [key, child] of Object.entries(value || {})) {
    const full = prefix ? `${prefix}.${key}` : key;
    if (child && typeof child === "object" && !Array.isArray(child)) {
      keys.push(...nestedKeys(child, full));
    } else {
      keys.push(full);
    }
  }
  return keys;
}

function coreDictionaries() {
  const keys = new Set();
  const namespaces = new Set();
  const root = loadExports(path.join(i18nDir, "en.ts"));
  for (const [key, value] of Object.entries(root.en || {})) {
    namespaces.add(key);
    if (value && typeof value === "object") {
      for (const nested of nestedKeys(value, key)) keys.add(nested);
    }
  }

  const pagesDir = path.join(i18nDir, "pages");
  for (const file of fs.readdirSync(pagesDir)) {
    if (!file.endsWith(".ts") || file === "index.ts") continue;
    const module = loadExports(path.join(pagesDir, file));
    for (const [namespace, locales] of Object.entries(module)) {
      if (!locales || typeof locales !== "object" || !locales.en) continue;
      namespaces.add(namespace);
      for (const key of nestedKeys(locales.en)) {
        keys.add(`${namespace}.${key}`);
      }
    }
  }
  return { keys, namespaces };
}

function sourceFiles(dir) {
  const files = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      if (entry.name === "node_modules" || entry.name === "dist") continue;
      files.push(...sourceFiles(full));
      continue;
    }
    if (!/\.(tsx?|jsx?)$/.test(entry.name)) continue;
    if (/\.(test|spec)\./.test(entry.name) || entry.name.endsWith(".d.ts")) continue;
    files.push(full);
  }
  return files;
}

function usedKeys(files) {
  const keys = new Set();
  const call = /\bt\(\s*["'`]([A-Za-z0-9_.-]+)["'`]/g;
  for (const file of files) {
    const source = fs.readFileSync(file, "utf8");
    for (const match of source.matchAll(call)) keys.add(match[1]);
  }
  return keys;
}

const pluginRoot = process.argv[2];
if (!pluginRoot) {
  console.error("usage: node scripts/check-plugin-i18n.mjs <plugins-checkout>");
  process.exit(2);
}
if (!fs.existsSync(pluginRoot)) {
  console.error(`plugin checkout not found: ${pluginRoot}`);
  process.exit(2);
}

const { keys: known, namespaces: coreNamespaces } = coreDictionaries();
const missing = [];
for (const entry of fs.readdirSync(pluginRoot, { withFileTypes: true })) {
  if (!entry.isDirectory()) continue;
  const web = path.join(pluginRoot, entry.name, "web");
  if (!fs.existsSync(web)) continue;
  for (const key of usedKeys(sourceFiles(web))) {
    const namespace = key.split(".")[0];
    if (!coreNamespaces.has(namespace)) continue;
    if (!known.has(key)) missing.push(`${entry.name}: ${key}`);
  }
}

if (missing.length > 0) {
  console.error(
    `Found ${missing.length} translation key(s) that are not in the core dictionaries:`,
  );
  for (const item of missing.sort()) console.error(`  ${item}`);
  process.exit(1);
}

console.log("Plugin translation keys resolve against the core dictionaries.");
