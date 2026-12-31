package codegen

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func emitClientTS(ops []resolvedOp) string {
	var schemaImports []string
	var typeImports []string
	hasJSONBody := false
	for _, op := range ops {
		if op.HasInput {
			schemaImports = append(schemaImports, op.InputSchemaVar)
			typeImports = append(typeImports, op.InputTypeName)
		}
		if op.RespKind == respJSON {
			schemaImports = append(schemaImports, op.OutputSchemaVar)
		}
		typeImports = append(typeImports, op.OutputTypeName)
		if op.HasBody && (op.BodyContentType == "" || isJSONMediaType(op.BodyContentType)) {
			hasJSONBody = true
		}
	}
	schemaImports = dedupeStrings(schemaImports)
	sort.Strings(schemaImports)
	typeImports = dedupeStrings(typeImports)
	sort.Strings(typeImports)

	var b strings.Builder
	if len(schemaImports) > 0 {
		b.WriteString("import {\n")
		for _, name := range schemaImports {
			b.WriteString("  ")
			b.WriteString(name)
			b.WriteString(",\n")
		}
		b.WriteString(`} from "./schemas";` + "\n")
	}
	if len(typeImports) > 0 {
		b.WriteString("import type {\n")
		for _, name := range typeImports {
			b.WriteString("  ")
			b.WriteString(name)
			b.WriteString(",\n")
		}
		b.WriteString(`} from "./types";` + "\n")
	}
	if len(schemaImports) > 0 || len(typeImports) > 0 {
		b.WriteString("\n")
	}

	b.WriteString(`export const OCTARQ_API_BASE_URL = "";` + "\n\n")
	b.WriteString(`export interface RequestOptions {
  baseUrl?: string;
  signal?: AbortSignal;
  init?: RequestInit;
}

export class OctarqApiError extends Error {
  readonly status: number;
  readonly body: unknown;

  constructor(status: number, body: unknown, message?: string) {
    super(message ?? ` + "`Request failed with status ${status}`" + `);
    this.name = "OctarqApiError";
    this.status = status;
    this.body = body;
  }
}
`)

	if len(ops) > 0 {
		b.WriteString(`
function buildURL(baseUrl: string, path: string, query?: object): string {
  const full = baseUrl + path;
  if (!query) {
    return full;
  }
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v === undefined) {
      continue;
    }
    if (Array.isArray(v)) {
      for (const item of v) {
        if (item !== undefined) {
          params.append(k, String(item));
        }
      }
      continue;
    }
    params.append(k, String(v));
  }
  const qs = params.toString();
  return qs ? ` + "`${full}?${qs}`" + ` : full;
}

async function readResponseText(response: Response): Promise<string> {
  if (response.status === 204 || response.status === 205) {
    return "";
  }
  return response.text();
}

async function parseErrorBody(response: Response): Promise<unknown> {
  const text = await readResponseText(response);
  if (!text) {
    return undefined;
  }
  const ct = response.headers.get("content-type") ?? "";
  if (ct.includes("json")) {
    try {
      return JSON.parse(text);
    } catch {
      return text;
    }
  }
  return text;
}
`)
	}

	if hasJSONBody {
		b.WriteString(`
function mergeHeaders(base: Record<string, string>, extra?: HeadersInit): Headers {
  const headers = new Headers(base);
  if (extra) {
    new Headers(extra).forEach((value, key) => {
      headers.set(key, value);
    });
  }
  return headers;
}
`)
	}

	for _, op := range ops {
		b.WriteString("\nexport async function ")
		b.WriteString(op.FuncName)
		b.WriteString("(")
		if op.HasInput {
			b.WriteString("input: ")
			b.WriteString(op.InputTypeName)
			if !op.InputRequired {
				b.WriteString(" = {}")
			}
			b.WriteString(", options?: RequestOptions")
		} else {
			b.WriteString("options?: RequestOptions")
		}
		b.WriteString("): Promise<")
		b.WriteString(op.OutputTypeName)
		b.WriteString("> {\n")

		if op.HasInput {
			b.WriteString("  const parsed = ")
			b.WriteString(op.InputSchemaVar)
			b.WriteString(".parse(input);\n")
		}

		pathExpr := buildPathTemplate(op.Path, op.PathParams)
		queryArg := "undefined"
		if len(op.QueryParams) > 0 {
			queryArg = "parsed.query"
		}
		b.WriteString("  const baseUrl = options?.baseUrl ?? OCTARQ_API_BASE_URL;\n")
		b.WriteString("  const url = buildURL(baseUrl, ")
		b.WriteString(pathExpr)
		b.WriteString(", ")
		b.WriteString(queryArg)
		b.WriteString(");\n")

		if op.HasBody {
			ct := op.BodyContentType
			if ct == "" {
				ct = "application/json"
			}
			if isJSONMediaType(ct) {
				b.WriteString("  const hasBody = parsed.body !== undefined;\n")
				b.WriteString("  const headers = mergeHeaders(\n")
				b.WriteString("    hasBody ? { \"Content-Type\": \"application/json\" } : {},\n")
				b.WriteString("    options?.init?.headers,\n")
				b.WriteString("  );\n")
				b.WriteString("  const body: BodyInit | undefined = hasBody ? JSON.stringify(parsed.body) : undefined;\n")
			} else {
				b.WriteString("  const headers = new Headers(options?.init?.headers);\n")
				b.WriteString("  const body = parsed.body as unknown as BodyInit | undefined;\n")
			}
		} else {
			b.WriteString("  const headers = new Headers(options?.init?.headers);\n")
		}

		b.WriteString("  const response = await fetch(url, {\n")
		b.WriteString("    ...options?.init,\n")
		b.WriteString("    method: ")
		b.WriteString(strconv.Quote(op.Method))
		b.WriteString(",\n")
		b.WriteString("    headers,\n")
		if op.HasBody {
			b.WriteString("    body,\n")
		}
		b.WriteString("    credentials: \"include\",\n")
		b.WriteString("    signal: options?.signal ?? options?.init?.signal,\n")
		b.WriteString("  });\n")
		b.WriteString("  if (!response.ok) {\n")
		b.WriteString("    throw new OctarqApiError(response.status, await parseErrorBody(response));\n")
		b.WriteString("  }\n")

		switch op.RespKind {
		case respEmpty:
			b.WriteString("  return undefined as ")
			b.WriteString(op.OutputTypeName)
			b.WriteString(";\n")
		case respText:
			b.WriteString("  return readResponseText(response);\n")
		case respJSON:
			b.WriteString("  const text = await readResponseText(response);\n")
			b.WriteString("  const data: unknown = text ? JSON.parse(text) : null;\n")
			b.WriteString("  return ")
			b.WriteString(op.OutputSchemaVar)
			b.WriteString(".parse(data);\n")
		default:
			b.WriteString("  const text = await readResponseText(response);\n")
			b.WriteString("  const ct = response.headers.get(\"content-type\") ?? \"\";\n")
			b.WriteString("  if (ct.includes(\"json\") && text) {\n")
			b.WriteString("    return JSON.parse(text) as unknown;\n")
			b.WriteString("  }\n")
			b.WriteString("  return text;\n")
		}

		b.WriteString("}\n")
	}

	return b.String()
}

func buildPathTemplate(path string, pathParams []*Parameter) string {
	if len(pathParams) == 0 {
		return strconv.Quote(path)
	}
	paramSet := make(map[string]bool, len(pathParams))
	for _, p := range pathParams {
		paramSet[p.Name] = true
	}
	var b strings.Builder
	b.WriteByte('`')
	rest := path
	for {
		start := strings.IndexByte(rest, '{')
		if start < 0 {
			b.WriteString(escapeTemplateLiteral(rest))
			break
		}
		b.WriteString(escapeTemplateLiteral(rest[:start]))
		end := strings.IndexByte(rest[start:], '}')
		if end < 0 {
			b.WriteString(escapeTemplateLiteral(rest[start:]))
			break
		}
		name := rest[start+1 : start+end]
		if paramSet[name] {
			b.WriteString("${encodeURIComponent(String(")
			b.WriteString(formatMemberAccess("parsed.path", name))
			b.WriteString("))}")
		} else {
			b.WriteString(escapeTemplateLiteral(rest[start : start+end+1]))
		}
		rest = rest[start+end+1:]
	}
	b.WriteByte('`')
	return b.String()
}

func escapeTemplateLiteral(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "`", "\\`")
	s = strings.ReplaceAll(s, "${", "\\${")
	return s
}

func emitHooksTS(ops []resolvedOp) string {
	if len(ops) == 0 {
		return "export {};\n"
	}

	hasQuery := false
	hasMutation := false
	var fnImports []string
	var typeImports []string

	for _, op := range ops {
		if op.IsQuery {
			hasQuery = true
		} else {
			hasMutation = true
		}
		fnImports = append(fnImports, op.FuncName)
		if op.HasInput {
			typeImports = append(typeImports, op.InputTypeName)
		}
		typeImports = append(typeImports, op.OutputTypeName)
	}
	fnImports = dedupeStrings(fnImports)
	sort.Strings(fnImports)
	typeImports = dedupeStrings(typeImports)
	sort.Strings(typeImports)

	var rqImports []string
	if hasQuery {
		rqImports = append(rqImports, "useQuery", "type UseQueryOptions")
	}
	if hasMutation {
		rqImports = append(rqImports, "useMutation", "type UseMutationOptions")
	}

	var b strings.Builder
	if len(rqImports) > 0 {
		b.WriteString("import { ")
		b.WriteString(strings.Join(rqImports, ", "))
		b.WriteString(` } from "@tanstack/react-query";` + "\n")
	}
	if len(fnImports) > 0 {
		b.WriteString("import {\n")
		b.WriteString("  type OctarqApiError,\n")
		b.WriteString("  type RequestOptions,\n")
		for _, fn := range fnImports {
			b.WriteString("  ")
			b.WriteString(fn)
			b.WriteString(",\n")
		}
		b.WriteString(`} from "./client";` + "\n")
	}
	if len(typeImports) > 0 {
		b.WriteString("import type {\n")
		for _, name := range typeImports {
			b.WriteString("  ")
			b.WriteString(name)
			b.WriteString(",\n")
		}
		b.WriteString(`} from "./types";` + "\n")
	}

	for _, op := range ops {
		if op.IsQuery {
			b.WriteString("\nexport type ")
			b.WriteString(op.TypePrefix)
			b.WriteString("QueryOptions = Omit<UseQueryOptions<")
			b.WriteString(op.OutputTypeName)
			b.WriteString(", OctarqApiError, ")
			b.WriteString(op.OutputTypeName)
			b.WriteString(", readonly unknown[]>, \"queryKey\" | \"queryFn\"> & { request?: RequestOptions };\n\n")

			b.WriteString("export function ")
			b.WriteString(op.HookName)
			b.WriteString("(")
			if op.HasInput {
				b.WriteString("input: ")
				b.WriteString(op.InputTypeName)
				if !op.InputRequired {
					b.WriteString(" = {}")
				}
				b.WriteString(", options?: ")
				b.WriteString(op.TypePrefix)
				b.WriteString("QueryOptions")
			} else {
				b.WriteString("options?: ")
				b.WriteString(op.TypePrefix)
				b.WriteString("QueryOptions")
			}
			b.WriteString(") {\n")
			b.WriteString("  const { request, ...queryOptions } = options ?? {};\n")
			keyInput := "null"
			if op.HasInput {
				keyInput = "input"
			}
			b.WriteString(fmt.Sprintf("  const queryKey: readonly unknown[] = [\"octarq\", %s, %s, %s];\n", strconv.Quote(op.Method), strconv.Quote(op.Path), keyInput))
			b.WriteString("  return useQuery({\n")
			b.WriteString("    ...queryOptions,\n")
			b.WriteString("    queryKey,\n")
			if op.HasInput {
				b.WriteString(fmt.Sprintf("    queryFn: ({ signal }) => %s(input, { ...request, signal: request?.signal ?? signal }),\n", op.FuncName))
			} else {
				b.WriteString(fmt.Sprintf("    queryFn: ({ signal }) => %s({ ...request, signal: request?.signal ?? signal }),\n", op.FuncName))
			}
			b.WriteString("  });\n")
			b.WriteString("}\n")
		} else {
			vars := "void"
			if op.HasInput {
				if op.InputRequired {
					vars = op.InputTypeName
				} else {
					vars = op.InputTypeName + " | void"
				}
			}
			b.WriteString("\nexport type ")
			b.WriteString(op.TypePrefix)
			b.WriteString("MutationOptions = Omit<UseMutationOptions<")
			b.WriteString(op.OutputTypeName)
			b.WriteString(", OctarqApiError, ")
			b.WriteString(vars)
			b.WriteString(">, \"mutationFn\"> & { request?: RequestOptions };\n\n")

			b.WriteString("export function ")
			b.WriteString(op.HookName)
			b.WriteString("(options?: ")
			b.WriteString(op.TypePrefix)
			b.WriteString("MutationOptions) {\n")
			b.WriteString("  const { request, ...mutationOptions } = options ?? {};\n")
			b.WriteString("  return useMutation({\n")
			b.WriteString("    ...mutationOptions,\n")
			if op.HasInput {
				if op.InputRequired {
					b.WriteString(fmt.Sprintf("    mutationFn: (input: %s) => %s(input, request),\n", op.InputTypeName, op.FuncName))
				} else {
					b.WriteString(fmt.Sprintf("    mutationFn: (input: %s | void) => %s(input === undefined ? {} : input, request),\n", op.InputTypeName, op.FuncName))
				}
			} else {
				b.WriteString(fmt.Sprintf("    mutationFn: () => %s(request),\n", op.FuncName))
			}
			b.WriteString("  });\n")
			b.WriteString("}\n")
		}
	}

	return b.String()
}

func emitIndexTS() string {
	return strings.Join([]string{
		`export * from "./types";`,
		`export * from "./schemas";`,
		`export * from "./client";`,
		`export * from "./hooks";`,
		"",
	}, "\n")
}
