package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const realisticSpec = `{
  "openapi": "3.1.0",
  "info": {
    "title": "Tickets API",
    "version": "1.0.0"
  },
  "components": {
    "schemas": {
      "TicketStatus": {
        "type": "string",
        "enum": ["open", "closed", "pending"]
      },
      "Ticket": {
        "type": "object",
        "required": ["id", "title", "status"],
        "properties": {
          "id": { "type": "string" },
          "title": { "type": "string" },
          "status": { "$ref": "#/components/schemas/TicketStatus" },
          "note": { "type": ["string", "null"] },
          "tags": {
            "type": "array",
            "items": { "type": "string" }
          },
          "metadata": {
            "type": "object",
            "additionalProperties": { "type": "string" }
          },
          "parent": { "$ref": "#/components/schemas/Ticket" }
        }
      },
      "CreateTicketRequest": {
        "type": "object",
        "required": ["title"],
        "properties": {
          "title": { "type": "string" },
          "note": { "type": "string", "nullable": true },
          "tags": {
            "type": "array",
            "items": { "type": "string" }
          }
        }
      }
    }
  },
  "paths": {
    "/api/tickets": {
      "get": {
        "operationId": "listTickets",
        "parameters": [
          {
            "name": "status",
            "in": "query",
            "required": false,
            "schema": { "$ref": "#/components/schemas/TicketStatus" }
          },
          {
            "name": "limit",
            "in": "query",
            "required": false,
            "schema": { "type": "integer" }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "type": "array",
                  "items": { "$ref": "#/components/schemas/Ticket" }
                }
              }
            }
          }
        }
      },
      "post": {
        "operationId": "createTicket",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": { "$ref": "#/components/schemas/CreateTicketRequest" }
            }
          }
        },
        "responses": {
          "201": {
            "description": "Created",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/Ticket" }
              }
            }
          }
        }
      }
    },
    "/api/tickets/{id}": {
      "get": {
        "operationId": "getTicket",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": { "type": "string" }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/Ticket" }
              }
            }
          }
        }
      },
      "delete": {
        "operationId": "deleteTicket",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": { "type": "string" }
          }
        ],
        "responses": {
          "204": {
            "description": "No Content"
          }
        }
      }
    },
    "/api/tickets/{id}/export": {
      "get": {
        "operationId": "exportTicket",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": { "type": "string" }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "text/plain": {
                "schema": { "type": "string" }
              }
            }
          }
        }
      }
    }
  }
}`

func TestGenerateRealisticFixture(t *testing.T) {
	dir := t.TempDir()
	written, err := Generate([]byte(realisticSpec), dir)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(written) != 5 {
		t.Fatalf("written count = %d, want 5: %v", len(written), written)
	}

	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if strings.Contains(string(b), "//") || strings.Contains(string(b), "/*") {
			t.Errorf("%s contains a comment", name)
		}
		return string(b)
	}

	typesTS := read("types.ts")
	for _, want := range []string{
		"export type TicketStatus =",
		"export interface Ticket {",
		"note?: string | null;",
		"parent?: Ticket;",
		"export interface CreateTicketRequest {",
		"export interface ListTicketsInput {",
		"export interface CreateTicketInput {",
		"export interface GetTicketInput {",
		"export interface DeleteTicketInput {",
		"export interface ExportTicketInput {",
	} {
		if !strings.Contains(typesTS, want) {
			t.Errorf("types.ts missing %q:\n%s", want, typesTS)
		}
	}

	schemasTS := read("schemas.ts")
	for _, want := range []string{
		`import { z } from "zod";`,
		"export const TicketStatusSchema: z.ZodType<TicketStatus> =",
		"export const TicketSchema: z.ZodType<Ticket> =",
		"z.lazy(() => TicketStatusSchema)",
		"z.lazy(() => TicketSchema)",
		"z.record(z.string(), z.string())",
		".nullable()",
		".optional()",
	} {
		if !strings.Contains(schemasTS, want) {
			t.Errorf("schemas.ts missing %q:\n%s", want, schemasTS)
		}
	}

	clientTS := read("client.ts")
	for _, want := range []string{
		`export class OctarqApiError extends Error`,
		`export const OCTARQ_API_BASE_URL = "";`,
		`export interface RequestOptions`,
		`encodeURIComponent`,
		`URLSearchParams`,
		`"Content-Type": "application/json"`,
		`credentials: "include"`,
		`response.status === 204`,
		`response.text()`,
		`return undefined as`,
		`export async function listTickets(`,
		`export async function createTicket(`,
		`export async function getTicket(`,
		`export async function deleteTicket(`,
		`export async function exportTicket(`,
	} {
		if !strings.Contains(clientTS, want) {
			t.Errorf("client.ts missing %q:\n%s", want, clientTS)
		}
	}

	hooksTS := read("hooks.ts")
	for _, want := range []string{
		`from "@tanstack/react-query"`,
		`from "./client"`,
		`from "./types"`,
		`export function useListTickets(`,
		`export function useGetTicket(`,
		`export function useExportTicket(`,
		`export function useCreateTicket(`,
		`export function useDeleteTicket(`,
		`useQuery(`,
		`useMutation(`,
		`Omit<`,
	} {
		if !strings.Contains(hooksTS, want) {
			t.Errorf("hooks.ts missing %q:\n%s", want, hooksTS)
		}
	}
	if strings.Contains(hooksTS, `"./schemas"`) || strings.Contains(hooksTS, `"zod"`) {
		t.Errorf("hooks.ts must only import @tanstack/react-query, ./client, and ./types:\n%s", hooksTS)
	}

	indexTS := read("index.ts")
	for _, want := range []string{
		`export * from "./types";`,
		`export * from "./schemas";`,
		`export * from "./client";`,
		`export * from "./hooks";`,
	} {
		if !strings.Contains(indexTS, want) {
			t.Errorf("index.ts missing %q:\n%s", want, indexTS)
		}
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	dirA := t.TempDir()
	dirB := t.TempDir()
	if _, err := Generate([]byte(realisticSpec), dirA); err != nil {
		t.Fatalf("first Generate: %v", err)
	}
	if _, err := Generate([]byte(realisticSpec), dirB); err != nil {
		t.Fatalf("second Generate: %v", err)
	}
	for _, name := range []string{"types.ts", "schemas.ts", "client.ts", "hooks.ts", "index.ts"} {
		a, err := os.ReadFile(filepath.Join(dirA, name))
		if err != nil {
			t.Fatalf("read A %s: %v", name, err)
		}
		b, err := os.ReadFile(filepath.Join(dirB, name))
		if err != nil {
			t.Fatalf("read B %s: %v", name, err)
		}
		if string(a) != string(b) {
			t.Errorf("%s differs across runs", name)
		}
	}
}

func TestGenerateFailClosed(t *testing.T) {
	cases := []struct {
		name string
		spec string
	}{
		{"empty", ""},
		{"invalid_json", "{not json"},
		{"missing_openapi", `{"info":{"title":"x"},"paths":{}}`},
		{"unsupported_openapi", `{"openapi":"2.0","paths":{}}`},
		{"unresolved_ref", `{"openapi":"3.1.0","paths":{"/x":{"get":{"responses":{"200":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Missing"}}}}}}}}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "out")
			if _, err := Generate([]byte(tc.spec), dir); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if _, err := os.Stat(dir); err == nil {
				t.Errorf("expected no output directory for failed %s", tc.name)
			}
		})
	}
}

func TestGenerateSchemaConstructsAndEdgeCases(t *testing.T) {
	const edgeSpec = `{
  "openapi": "3.1.0",
  "info": { "title": "Edge API", "version": "1.0.0" },
  "components": {
    "schemas": {
      "ConstKind": { "const": "v1" },
      "StrictObj": {
        "type": "object",
        "required": ["id"],
        "properties": { "id": { "type": "string" } },
        "additionalProperties": false
      },
      "LooseObj": {
        "type": "object",
        "properties": { "id": { "type": "string" } },
        "additionalProperties": true
      },
      "TypedExtra": {
        "type": "object",
        "properties": { "id": { "type": "string" } },
        "additionalProperties": { "type": "number" }
      },
      "Combined": {
        "allOf": [
          { "$ref": "#/components/schemas/StrictObj" },
          { "type": "object", "properties": { "extra": { "type": "boolean" } } }
        ]
      },
      "Choice": {
        "oneOf": [
          { "type": "string" },
          { "type": "integer" }
        ]
      },
      "Flexible": {
        "anyOf": [
          { "type": "boolean" },
          { "type": "null" }
        ]
      }
    }
  },
  "paths": {
    "/api/ping": {
      "post": {
        "operationId": "triggerPing",
        "responses": {
          "204": { "description": "No Content" }
        }
      }
    },
    "/api/sync": {
      "post": {
        "operationId": "syncItems",
        "requestBody": {
          "required": false,
          "content": {
            "application/json": {
              "schema": { "$ref": "#/components/schemas/StrictObj" }
            }
          }
        },
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": { "$ref": "#/components/schemas/Combined" }
              }
            }
          }
        }
      }
    }
  }
}`

	dir := t.TempDir()
	if _, err := Generate([]byte(edgeSpec), dir); err != nil {
		t.Fatalf("Generate edgeSpec: %v", err)
	}

	readFile := func(d, name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(d, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(b)
	}

	typesTS := readFile(dir, "types.ts")
	for _, want := range []string{
		`export type ConstKind = "v1";`,
		`& Record<string, number>`,
		`StrictObj & {`,
		`string | number`,
		`boolean | null`,
	} {
		if !strings.Contains(typesTS, want) {
			t.Errorf("types.ts missing %q:\n%s", want, typesTS)
		}
	}

	schemasTS := readFile(dir, "schemas.ts")
	for _, want := range []string{
		`z.literal("v1")`,
		`z.strictObject({`,
		`z.looseObject({`,
		`.catchall(z.number())`,
		`z.intersection(`,
		`z.union([z.string(), z.number().int()])`,
		`z.union([z.boolean(), z.null()])`,
		`z.void()`,
	} {
		if !strings.Contains(schemasTS, want) {
			t.Errorf("schemas.ts missing %q:\n%s", want, schemasTS)
		}
	}

	hooksTS := readFile(dir, "hooks.ts")
	for _, want := range []string{
		`UseMutationOptions<TriggerPingOutput, OctarqApiError, void>`,
		`UseMutationOptions<SyncItemsOutput, OctarqApiError, SyncItemsInput | void>`,
		`export function useTriggerPing(`,
		`export function useSyncItems(`,
	} {
		if !strings.Contains(hooksTS, want) {
			t.Errorf("hooks.ts missing %q:\n%s", want, hooksTS)
		}
	}

	emptyDir := t.TempDir()
	if _, err := Generate([]byte(`{"openapi":"3.1.0","paths":{}}`), emptyDir); err != nil {
		t.Fatalf("Generate empty spec: %v", err)
	}
	if got := readFile(emptyDir, "schemas.ts"); got != "export {};\n" {
		t.Errorf("empty schemas.ts = %q, want export {};", got)
	}
	if got := readFile(emptyDir, "hooks.ts"); got != "export {};\n" {
		t.Errorf("empty hooks.ts = %q, want export {};", got)
	}
	if got := readFile(emptyDir, "client.ts"); strings.Contains(got, "function buildURL") {
		t.Errorf("empty client.ts should not emit unused buildURL helper:\n%s", got)
	}
}

func TestGenerateVariantsParametersAndErrors(t *testing.T) {
	const variantSpec = `{
  "openapi": "3.1.0",
  "info": { "title": "Variant API", "version": "1.0.0" },
  "components": {
    "schemas": {
      "Base": { "type": "object", "properties": { "id": { "type": "string" } } },
      "NullableRef": { "$ref": "#/components/schemas/Base", "nullable": true },
      "NullableConst": { "const": "v1", "nullable": true },
      "NullConst": { "const": null, "nullable": true },
      "NullableEnum": { "type": "string", "enum": ["a", "b"], "nullable": true },
      "EnumWithNull": { "type": ["string", "null"], "enum": ["a", null] },
      "SingleEnum": { "enum": ["only"] },
      "MixedEnum": { "enum": ["a", 1, true, null] },
      "NullableAllOf": {
        "nullable": true,
        "allOf": [
          { "$ref": "#/components/schemas/Base" },
          { "type": "object", "properties": { "x": { "type": "integer" } } }
        ]
      },
      "SingletonOneOf": { "nullable": true, "oneOf": [{ "type": "string" }] },
      "NullableAnyOf": { "nullable": true, "anyOf": [{ "type": "number" }, { "type": "boolean" }] },
      "ArrayUnion": { "type": "array", "items": { "oneOf": [{ "type": "string" }, { "type": "integer" }] } },
      "NoItemsArray": { "type": "array" },
      "InferredObject": { "properties": { "z": { "type": "boolean" } }, "required": ["z"] },
      "InferredArray": { "items": { "type": "string" } },
      "StrictEmpty": { "type": "object", "additionalProperties": false },
      "LooseEmpty": { "type": "object", "additionalProperties": true },
      "TypedEmpty": { "type": "object", "additionalProperties": { "type": "string" } },
      "NullableString": { "type": "string", "nullable": true },
      "NullOnly": { "type": ["null"] },
      "MixedType": { "type": ["string", "integer", "null"] },
      "EmptySchema": {},
      "Quoted": {
        "type": "object",
        "required": ["x-api-key"],
        "properties": {
          "normal": { "type": "integer" },
          "x-api-key": { "type": "string" }
        }
      }
    }
  },
  "paths": {
    "/api/items/{item-id}": {
      "get": {
        "parameters": [
          { "name": "item-id", "in": "path", "required": true, "schema": { "type": "string" } },
          { "name": "x-filter", "in": "query", "required": false, "schema": { "type": "string" } },
          { "name": "page", "in": "query", "required": true, "schema": { "type": "integer" } }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": { "application/json": { "schema": { "$ref": "#/components/schemas/Quoted" } } }
          }
        }
      }
    },
    "/api/upload": {
      "post": {
        "operationId": "uploadText",
        "requestBody": {
          "required": false,
          "content": { "text/plain": { "schema": { "type": "string" } } }
        },
        "responses": {
          "200": { "description": "OK", "content": { "text/plain": { "schema": { "type": "string" } } } }
        }
      }
    },
    "/api/raw": {
      "get": {
        "operationId": "rawStream",
        "responses": {
          "200": { "description": "OK", "content": { "application/octet-stream": { "schema": { "type": "string" } } } }
        }
      }
    },
    "/api/delete": {
      "delete": { "operationId": "delete", "responses": { "204": { "description": "No Content" } } }
    },
    "/api/a": {
      "get": { "operationId": "same", "responses": { "204": { "description": "No Content" } } }
    },
    "/api/b": {
      "get": { "operationId": "same", "responses": { "204": { "description": "No Content" } } }
    }
  }
}`

	dir := t.TempDir()
	if _, err := Generate([]byte(variantSpec), dir); err != nil {
		t.Fatalf("Generate variantSpec: %v", err)
	}
	readFile := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(b)
	}

	typesTS := readFile("types.ts")
	for _, want := range []string{
		`Base | null`,
		`"v1" | null`,
		`export type NullConst = null;`,
		`"a" | "b" | null`,
		`export type EnumWithNull = "a" | null;`,
		`export type NullableAllOf = (Base & {`,
		`export type SingletonOneOf = string | null;`,
		`number | boolean | null`,
		`Array<string | number>`,
		`NoItemsArray = unknown[]`,
		`normal?: number;`,
		`"x-api-key": string;`,
		`InferredObject {`,
		`InferredArray = string[]`,
		`StrictEmpty = Record<string, never>`,
		`LooseEmpty = Record<string, unknown>`,
		`TypedEmpty = Record<string, string>`,
		`NullableString = string | null`,
		`NullOnly = null`,
		`MixedType = string | number | null`,
		`EmptySchema = unknown`,
	} {
		if !strings.Contains(typesTS, want) {
			t.Errorf("types.ts missing %q:\n%s", want, typesTS)
		}
	}

	schemasTS := readFile("schemas.ts")
	for _, want := range []string{
		`z.lazy(() => BaseSchema).nullable()`,
		`z.literal("v1").nullable()`,
		`z.null()`,
		`z.literal("only")`,
		`z.literal("a"), z.literal(1), z.literal(true), z.null()`,
		`z.intersection(z.lazy(() => BaseSchema), z.object({`,
		`z.string().nullable()`,
		`z.union([z.number(), z.boolean()]).nullable()`,
		`z.array(z.union([z.string(), z.number().int()]))`,
		`z.array(z.unknown())`,
		`z.strictObject({})`,
		`z.record(z.string(), z.unknown())`,
		`z.record(z.string(), z.string())`,
		`"x-api-key": z.string(),`,
		`z.union([z.string(), z.number().int()]).nullable()`,
		`QuotedSchema: z.ZodType<Quoted> = z.object({`,
	} {
		if !strings.Contains(schemasTS, want) {
			t.Errorf("schemas.ts missing %q:\n%s", want, schemasTS)
		}
	}

	clientTS := readFile("client.ts")
	for _, want := range []string{
		`export async function getApiItemsByItemId(`,
		`parsed.path["item-id"]`,
		`export async function uploadText(`,
		`const body = parsed.body as unknown as BodyInit | undefined;`,
		`export async function rawStream(`,
	} {
		if !strings.Contains(clientTS, want) {
			t.Errorf("client.ts missing %q:\n%s", want, clientTS)
		}
	}

	hooksTS := readFile("hooks.ts")
	for _, want := range []string{
		`export function useGetApiItemsByItemId(`,
		`export function useUploadText(`,
		`export function useDeleteOp(`,
		`export function useSame(`,
		`export function useSame2(`,
	} {
		if !strings.Contains(hooksTS, want) {
			t.Errorf("hooks.ts missing %q:\n%s", want, hooksTS)
		}
	}

	errorCases := []struct {
		name    string
		spec    string
		wantErr string
	}{
		{"unsupported_schema_type", `{"openapi":"3.1.0","components":{"schemas":{"Bad":{"type":"bogus"}}},"paths":{}}`, `unsupported schema type "bogus"`},
		{"parameter_ref", `{"openapi":"3.1.0","paths":{"/x":{"get":{"parameters":[{"$ref":"#/components/parameters/X"}],"responses":{"204":{"description":"No Content"}}}}}}`, "unsupported parameter $ref"},
		{"invalid_additional_properties", `{"openapi":"3.1.0","components":{"schemas":{"Bad":{"type":"object","additionalProperties":"yes"}}},"paths":{}}`, "additionalProperties must be a boolean or schema object"},
		{"invalid_type_shape", `{"openapi":"3.1.0","components":{"schemas":{"Bad":{"type":7}}},"paths":{}}`, "schema type must be a string or array"},
	}
	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			_, err := Generate([]byte(tc.spec), out)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Generate error = %v, want substring %q", err, tc.wantErr)
			}
			if _, statErr := os.Stat(out); statErr == nil {
				t.Errorf("failed generation created output directory")
			}
		})
	}
}
