// @vitest-environment node
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";
import { fileURLToPath } from "node:url";
import ts from "typescript";
import { describe, it } from "vitest";

const root = fileURLToPath(new URL("..", import.meta.url));
const entries = {
  index: fileURLToPath(new URL("./index.ts", import.meta.url)),
  ui: fileURLToPath(new URL("./ui/index.ts", import.meta.url)),
  testing: fileURLToPath(new URL("./testing/index.tsx", import.meta.url)),
};
const baselinePath = fileURLToPath(new URL("../testdata/sdk-api-baseline.json", import.meta.url));

function renderSignature(checker: ts.TypeChecker, signature: ts.Signature): string {
  return checker.signatureToString(
    signature,
    undefined,
    ts.TypeFormatFlags.NoTruncation | ts.TypeFormatFlags.WriteArrowStyleSignature,
  );
}

function renderType(checker: ts.TypeChecker, type: ts.Type, anchor: ts.Node): string {
  const text = checker.typeToString(type, undefined, ts.TypeFormatFlags.NoTruncation);
  const objectLike = (type.flags & ts.TypeFlags.Object) !== 0;
  const properties = objectLike
    ? checker
        .getPropertiesOfType(type)
        .filter((property) => (property.declarations ?? []).some((declaration) => declaration.getSourceFile().fileName.startsWith(root)))
        .map((property) => {
          const optional = property.flags & ts.SymbolFlags.Optional ? "?" : "";
          const propertyType = checker.getTypeOfSymbolAtLocation(property, property.valueDeclaration ?? property.declarations?.[0] ?? anchor);
          return `${property.name}${optional}: ${checker.typeToString(propertyType, undefined, ts.TypeFormatFlags.NoTruncation)}`;
        })
        .sort()
    : [];
  const calls = type.getCallSignatures().map((signature) => renderSignature(checker, signature)).sort();
  const constructs = type.getConstructSignatures().map((signature) => renderSignature(checker, signature)).sort();
  return [
    text,
    properties.length ? `{ ${properties.join("; ")} }` : "",
    calls.length ? `call ${calls.join(" | ")}` : "",
    constructs.length ? `new ${constructs.join(" | ")}` : "",
  ]
    .filter(Boolean)
    .join(" ");
}

function extractSurface(entry: string): Record<string, string> {
  const configPath = fileURLToPath(new URL("../tsconfig.json", import.meta.url));
  const read = ts.readConfigFile(configPath, ts.sys.readFile);
  if (read.error) {
    throw new Error(ts.flattenDiagnosticMessageText(read.error.messageText, "\n"));
  }
  const parsed = ts.parseJsonConfigFileContent(read.config, ts.sys, root);
  const program = ts.createProgram({ rootNames: [entry], options: { ...parsed.options, noEmit: true } });
  const checker = program.getTypeChecker();
  const source = program.getSourceFile(entry);
  if (!source) {
    throw new Error(`missing ${entry}`);
  }
  const moduleSymbol = checker.getSymbolAtLocation(source);
  if (!moduleSymbol) {
    throw new Error("SDK entry has no module symbol");
  }
  const surface: Record<string, string> = {};
  for (const exported of checker.getExportsOfModule(moduleSymbol)) {
    const target = exported.flags & ts.SymbolFlags.Alias ? checker.getAliasedSymbol(exported) : exported;
    const flags = target.flags;
    const declaration = target.valueDeclaration ?? target.declarations?.[0] ?? source;
    const valueType = checker.getTypeOfSymbolAtLocation(target, declaration);
    const declaredType = flags & (ts.SymbolFlags.Interface | ts.SymbolFlags.TypeAlias | ts.SymbolFlags.Class)
      ? checker.getDeclaredTypeOfSymbol(target)
      : undefined;
    const parts: string[] = [];
    if (flags & ts.SymbolFlags.Function) {
      parts.push(...valueType.getCallSignatures().map((signature) => renderSignature(checker, signature)).sort());
    } else if (declaredType) {
      parts.push(renderType(checker, declaredType, declaration));
      if (flags & ts.SymbolFlags.Class) {
        parts.push(...valueType.getConstructSignatures().map((signature) => renderSignature(checker, signature)).sort());
      }
    } else if (valueType) {
      parts.push(renderType(checker, valueType, declaration));
    }
    surface[exported.name] = [...new Set(parts)].filter(Boolean).join(" | ");
  }
  return Object.fromEntries(Object.entries(surface).sort(([a], [b]) => a.localeCompare(b)));
}

describe("public API surface", () => {
  it("matches the committed SDK API baseline", () => {
    const actual: Record<string, Record<string, string>> = {};
    for (const [name, entry] of Object.entries(entries)) {
      actual[name] = extractSurface(entry);
    }
    if (process.env.UPDATE_SDK_API_BASELINE === "1") {
      mkdirSync(dirname(baselinePath), { recursive: true });
      writeFileSync(baselinePath, `${JSON.stringify(actual, null, 2)}\n`);
    }
    const expected = JSON.parse(readFileSync(baselinePath, "utf8")) as Record<string, Record<string, string>>;
    const lines: string[] = [];
    for (const name of Object.keys(actual)) {
      const expectedEntry = expected[name] ?? {};
      const actualEntry = actual[name];
      const added = Object.keys(actualEntry).filter((symbol) => !(symbol in expectedEntry));
      const removed = Object.keys(expectedEntry).filter((symbol) => !(symbol in actualEntry));
      const changed = Object.keys(actualEntry).filter((symbol) => symbol in expectedEntry && actualEntry[symbol] !== expectedEntry[symbol]);
      lines.push(
        ...added.map((symbol) => `+ ${name}.${symbol}: ${actualEntry[symbol]}`),
        ...removed.map((symbol) => `- ${name}.${symbol}: ${expectedEntry[symbol]}`),
        ...changed.map((symbol) => `~ ${name}.${symbol}\n  old: ${expectedEntry[symbol]}\n  new: ${actualEntry[symbol]}`),
      );
    }
    for (const name of Object.keys(expected)) {
      if (!(name in actual)) {
        lines.push(`- entry ${name}`);
      }
    }
    if (lines.length > 0) {
      throw new Error(`SDK public API changed. Review it and run UPDATE_SDK_API_BASELINE=1 pnpm test -- src/apiSurface.test.ts\n${lines.join("\n")}`);
    }
  });
});
