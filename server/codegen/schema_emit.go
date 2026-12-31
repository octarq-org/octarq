package codegen

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func buildSchemaNameMap(doc *Document) ([]string, map[string]string) {
	rawNames := make([]string, 0, len(doc.Components.Schemas))
	for name := range doc.Components.Schemas {
		rawNames = append(rawNames, name)
	}
	sort.Strings(rawNames)

	used := map[string]int{}
	nameMap := make(map[string]string, len(rawNames))
	for _, raw := range rawNames {
		nameMap[raw] = uniqueIdent(toPascalCase(raw), used)
	}
	return rawNames, nameMap
}

func emitTypesTS(rawNames []string, schemaNames map[string]string, doc *Document, ops []resolvedOp) (string, error) {
	var b strings.Builder

	for _, raw := range rawNames {
		s := doc.Components.Schemas[raw]
		tsName := schemaNames[raw]
		if canEmitInterface(s) {
			body, err := emitTSObjectBody(s, schemaNames)
			if err != nil {
				return "", fmt.Errorf("component schema %q: %w", raw, err)
			}
			b.WriteString("export interface ")
			b.WriteString(tsName)
			b.WriteString(" ")
			b.WriteString(body)
			b.WriteString("\n\n")
		} else {
			tsExpr, err := emitTSSchema(s, schemaNames)
			if err != nil {
				return "", fmt.Errorf("component schema %q: %w", raw, err)
			}
			b.WriteString("export type ")
			b.WriteString(tsName)
			b.WriteString(" = ")
			b.WriteString(tsExpr)
			b.WriteString(";\n\n")
		}
	}

	for _, op := range ops {
		if op.HasBody {
			bodyExpr, err := emitTSSchema(op.BodySchema, schemaNames)
			if err != nil {
				return "", fmt.Errorf("%s %s body: %w", op.Method, op.Path, err)
			}
			b.WriteString("export type ")
			b.WriteString(op.BodyTypeName)
			b.WriteString(" = ")
			b.WriteString(bodyExpr)
			b.WriteString(";\n\n")
		}
		if op.HasInput {
			b.WriteString("export interface ")
			b.WriteString(op.InputTypeName)
			b.WriteString(" {\n")
			if len(op.PathParams) > 0 {
				b.WriteString("  path: {\n")
				for _, p := range op.PathParams {
					expr, err := emitTSSchema(p.Schema, schemaNames)
					if err != nil {
						return "", fmt.Errorf("%s %s path param %q: %w", op.Method, op.Path, p.Name, err)
					}
					b.WriteString("    ")
					b.WriteString(formatPropKey(p.Name))
					b.WriteString(": ")
					b.WriteString(expr)
					b.WriteString(";\n")
				}
				b.WriteString("  };\n")
			}
			if len(op.QueryParams) > 0 {
				allOpt := true
				for _, p := range op.QueryParams {
					if p.Required {
						allOpt = false
						break
					}
				}
				b.WriteString("  query")
				if allOpt {
					b.WriteString("?")
				}
				b.WriteString(": {\n")
				for _, p := range op.QueryParams {
					expr, err := emitTSSchema(p.Schema, schemaNames)
					if err != nil {
						return "", fmt.Errorf("%s %s query param %q: %w", op.Method, op.Path, p.Name, err)
					}
					b.WriteString("    ")
					b.WriteString(formatPropKey(p.Name))
					if !p.Required {
						b.WriteString("?")
					}
					b.WriteString(": ")
					b.WriteString(expr)
					b.WriteString(";\n")
				}
				b.WriteString("  };\n")
			}
			if op.HasBody {
				b.WriteString("  body")
				if !op.BodyRequired {
					b.WriteString("?")
				}
				b.WriteString(": ")
				b.WriteString(op.BodyTypeName)
				b.WriteString(";\n")
			}
			b.WriteString("}\n\n")
		}

		b.WriteString("export type ")
		b.WriteString(op.OutputTypeName)
		b.WriteString(" = ")
		switch op.RespKind {
		case respEmpty:
			b.WriteString("void")
		case respText:
			b.WriteString("string")
		case respJSON:
			expr, err := emitTSSchema(op.RespSchema, schemaNames)
			if err != nil {
				return "", fmt.Errorf("%s %s response: %w", op.Method, op.Path, err)
			}
			b.WriteString(expr)
		default:
			b.WriteString("unknown")
		}
		b.WriteString(";\n\n")
	}

	out := strings.TrimRight(b.String(), "\n")
	if out == "" {
		return "export {};\n", nil
	}
	return out + "\n", nil
}

func canEmitInterface(s *Schema) bool {
	if s == nil || s.Ref != "" || s.Nullable || s.HasConst || len(s.Enum) > 0 || len(s.AllOf) > 0 || len(s.OneOf) > 0 || len(s.AnyOf) > 0 {
		return false
	}
	if len(s.Type.Values) > 1 {
		return false
	}
	if len(s.Type.Values) == 1 && s.Type.Values[0] != "object" {
		return false
	}
	if len(s.Properties) == 0 {
		return false
	}
	if s.AdditionalProperties.Present {
		return false
	}
	return true
}

func emitTSSchema(s *Schema, schemaNames map[string]string) (string, error) {
	if s == nil {
		return "unknown", nil
	}
	nullable := s.Nullable
	if s.Ref != "" {
		name, err := resolveRefName(s.Ref, schemaNames)
		if err != nil {
			return "", err
		}
		if nullable {
			return name + " | null", nil
		}
		return name, nil
	}
	if s.HasConst {
		lit, err := emitTSLiteral(s.Const)
		if err != nil {
			return "", err
		}
		if nullable && s.Const != nil {
			return lit + " | null", nil
		}
		return lit, nil
	}
	if len(s.Enum) > 0 {
		parts := make([]string, 0, len(s.Enum))
		hasNull := false
		for _, v := range s.Enum {
			if v == nil {
				hasNull = true
			}
			lit, err := emitTSLiteral(v)
			if err != nil {
				return "", err
			}
			parts = append(parts, lit)
		}
		expr := strings.Join(parts, " | ")
		if nullable && !hasNull {
			return expr + " | null", nil
		}
		return expr, nil
	}
	if len(s.AllOf) > 0 {
		parts := make([]string, 0, len(s.AllOf))
		for _, sub := range s.AllOf {
			t, err := emitTSSchema(sub, schemaNames)
			if err != nil {
				return "", err
			}
			parts = append(parts, wrapParenIfUnion(t))
		}
		expr := strings.Join(parts, " & ")
		if nullable {
			return "(" + expr + ") | null", nil
		}
		return expr, nil
	}
	if len(s.OneOf) > 0 {
		return emitTSUnion(s.OneOf, schemaNames, nullable)
	}
	if len(s.AnyOf) > 0 {
		return emitTSUnion(s.AnyOf, schemaNames, nullable)
	}

	types := s.Type.Values
	if len(types) == 0 {
		if len(s.Properties) > 0 || s.AdditionalProperties.Present {
			types = []string{"object"}
		} else if s.Items != nil {
			types = []string{"array"}
		} else {
			return "unknown", nil
		}
	}

	parts := make([]string, 0, len(types))
	hasNull := false
	for _, tp := range types {
		if tp == "null" {
			hasNull = true
			parts = append(parts, "null")
			continue
		}
		t, err := emitTSSingleType(tp, s, schemaNames)
		if err != nil {
			return "", err
		}
		parts = append(parts, t)
	}
	if nullable && !hasNull {
		parts = append(parts, "null")
	}
	return strings.Join(dedupeStrings(parts), " | "), nil
}

func emitTSUnion(subs []*Schema, schemaNames map[string]string, nullable bool) (string, error) {
	parts := make([]string, 0, len(subs))
	hasNull := false
	for _, sub := range subs {
		t, err := emitTSSchema(sub, schemaNames)
		if err != nil {
			return "", err
		}
		if t == "null" {
			hasNull = true
		}
		parts = append(parts, t)
	}
	if nullable && !hasNull {
		parts = append(parts, "null")
	}
	return strings.Join(dedupeStrings(parts), " | "), nil
}

func emitTSSingleType(tp string, s *Schema, schemaNames map[string]string) (string, error) {
	switch tp {
	case "string":
		return "string", nil
	case "integer", "number":
		return "number", nil
	case "boolean":
		return "boolean", nil
	case "array":
		if s.Items == nil {
			return "unknown[]", nil
		}
		item, err := emitTSSchema(s.Items, schemaNames)
		if err != nil {
			return "", err
		}
		if strings.Contains(item, " | ") || strings.Contains(item, " & ") {
			return "Array<" + item + ">", nil
		}
		return item + "[]", nil
	case "object":
		return emitTSObjectBody(s, schemaNames)
	default:
		return "", fmt.Errorf("unsupported schema type %q", tp)
	}
}

func emitTSObjectBody(s *Schema, schemaNames map[string]string) (string, error) {
	reqSet := make(map[string]bool, len(s.Required))
	for _, r := range s.Required {
		reqSet[r] = true
	}
	propNames := make([]string, 0, len(s.Properties))
	for k := range s.Properties {
		propNames = append(propNames, k)
	}
	sort.Strings(propNames)

	if len(propNames) == 0 {
		if s.AdditionalProperties.Present {
			if !s.AdditionalProperties.Allow {
				return "Record<string, never>", nil
			}
			if s.AdditionalProperties.Schema != nil {
				val, err := emitTSSchema(s.AdditionalProperties.Schema, schemaNames)
				if err != nil {
					return "", err
				}
				return "Record<string, " + val + ">", nil
			}
		}
		return "Record<string, unknown>", nil
	}

	var b strings.Builder
	b.WriteString("{\n")
	for _, k := range propNames {
		expr, err := emitTSSchema(s.Properties[k], schemaNames)
		if err != nil {
			return "", fmt.Errorf("property %q: %w", k, err)
		}
		b.WriteString("  ")
		b.WriteString(formatPropKey(k))
		if !reqSet[k] {
			b.WriteString("?")
		}
		b.WriteString(": ")
		b.WriteString(expr)
		b.WriteString(";\n")
	}
	b.WriteString("}")
	if s.AdditionalProperties.Present && s.AdditionalProperties.Allow {
		val := "unknown"
		if s.AdditionalProperties.Schema != nil {
			var err error
			val, err = emitTSSchema(s.AdditionalProperties.Schema, schemaNames)
			if err != nil {
				return "", err
			}
		}
		b.WriteString(" & Record<string, ")
		b.WriteString(val)
		b.WriteString(">")
	}
	return b.String(), nil
}

func emitTSLiteral(v any) (string, error) {
	if v == nil {
		return "null", nil
	}
	switch x := v.(type) {
	case string:
		return strconv.Quote(x), nil
	case bool:
		return strconv.FormatBool(x), nil
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return "", fmt.Errorf("unsupported literal %T", v)
		}
		return string(b), nil
	}
}

func wrapParenIfUnion(t string) string {
	if strings.Contains(t, " | ") {
		return "(" + t + ")"
	}
	return t
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func emitSchemasTS(rawNames []string, schemaNames map[string]string, doc *Document, ops []resolvedOp) (string, error) {
	if len(rawNames) == 0 && len(ops) == 0 {
		return "export {};\n", nil
	}
	var typeImports []string
	for _, raw := range rawNames {
		typeImports = append(typeImports, schemaNames[raw])
	}
	for _, op := range ops {
		if op.HasBody {
			typeImports = append(typeImports, op.BodyTypeName)
		}
		if op.HasInput {
			typeImports = append(typeImports, op.InputTypeName)
		}
		typeImports = append(typeImports, op.OutputTypeName)
	}
	typeImports = dedupeStrings(typeImports)
	sort.Strings(typeImports)

	var b strings.Builder
	b.WriteString(`import { z } from "zod";` + "\n")
	if len(typeImports) > 0 {
		b.WriteString("import type {\n")
		for _, name := range typeImports {
			b.WriteString("  ")
			b.WriteString(name)
			b.WriteString(",\n")
		}
		b.WriteString(`} from "./types";` + "\n")
	}
	b.WriteString("\n")

	for _, raw := range rawNames {
		s := doc.Components.Schemas[raw]
		tsName := schemaNames[raw]
		zExpr, err := emitZodSchema(s, schemaNames)
		if err != nil {
			return "", fmt.Errorf("component schema %q: %w", raw, err)
		}
		b.WriteString("export const ")
		b.WriteString(tsName)
		b.WriteString("Schema: z.ZodType<")
		b.WriteString(tsName)
		b.WriteString("> = ")
		b.WriteString(zExpr)
		b.WriteString(";\n\n")
	}

	for _, op := range ops {
		if op.HasBody {
			bodyExpr, err := emitZodSchema(op.BodySchema, schemaNames)
			if err != nil {
				return "", fmt.Errorf("%s %s body: %w", op.Method, op.Path, err)
			}
			b.WriteString("export const ")
			b.WriteString(op.BodySchemaVar)
			b.WriteString(": z.ZodType<")
			b.WriteString(op.BodyTypeName)
			b.WriteString("> = ")
			b.WriteString(bodyExpr)
			b.WriteString(";\n\n")
		}
		if op.HasInput {
			b.WriteString("export const ")
			b.WriteString(op.InputSchemaVar)
			b.WriteString(": z.ZodType<")
			b.WriteString(op.InputTypeName)
			b.WriteString("> = z.object({\n")
			if len(op.PathParams) > 0 {
				b.WriteString("  path: z.object({\n")
				for _, p := range op.PathParams {
					expr, err := emitZodSchema(p.Schema, schemaNames)
					if err != nil {
						return "", fmt.Errorf("%s %s path param %q: %w", op.Method, op.Path, p.Name, err)
					}
					b.WriteString("    ")
					b.WriteString(formatPropKey(p.Name))
					b.WriteString(": ")
					b.WriteString(expr)
					b.WriteString(",\n")
				}
				b.WriteString("  }),\n")
			}
			if len(op.QueryParams) > 0 {
				allOpt := true
				for _, p := range op.QueryParams {
					if p.Required {
						allOpt = false
						break
					}
				}
				b.WriteString("  query: z.object({\n")
				for _, p := range op.QueryParams {
					expr, err := emitZodSchema(p.Schema, schemaNames)
					if err != nil {
						return "", fmt.Errorf("%s %s query param %q: %w", op.Method, op.Path, p.Name, err)
					}
					if !p.Required {
						expr += ".optional()"
					}
					b.WriteString("    ")
					b.WriteString(formatPropKey(p.Name))
					b.WriteString(": ")
					b.WriteString(expr)
					b.WriteString(",\n")
				}
				b.WriteString("  })")
				if allOpt {
					b.WriteString(".optional()")
				}
				b.WriteString(",\n")
			}
			if op.HasBody {
				b.WriteString("  body: ")
				b.WriteString(op.BodySchemaVar)
				if !op.BodyRequired {
					b.WriteString(".optional()")
				}
				b.WriteString(",\n")
			}
			b.WriteString("});\n\n")
		}

		b.WriteString("export const ")
		b.WriteString(op.OutputSchemaVar)
		b.WriteString(": z.ZodType<")
		b.WriteString(op.OutputTypeName)
		b.WriteString("> = ")
		switch op.RespKind {
		case respEmpty:
			b.WriteString("z.void()")
		case respText:
			b.WriteString("z.string()")
		case respJSON:
			expr, err := emitZodSchema(op.RespSchema, schemaNames)
			if err != nil {
				return "", fmt.Errorf("%s %s response: %w", op.Method, op.Path, err)
			}
			b.WriteString(expr)
		default:
			b.WriteString("z.unknown()")
		}
		b.WriteString(";\n\n")
	}

	return strings.TrimRight(b.String(), "\n") + "\n", nil
}

func emitZodSchema(s *Schema, schemaNames map[string]string) (string, error) {
	if s == nil {
		return "z.unknown()", nil
	}
	nullable := s.Nullable
	if s.Ref != "" {
		name, err := resolveRefName(s.Ref, schemaNames)
		if err != nil {
			return "", err
		}
		expr := "z.lazy(() => " + name + "Schema)"
		if nullable {
			return expr + ".nullable()", nil
		}
		return expr, nil
	}
	if s.HasConst {
		lit, err := emitZodLiteral(s.Const)
		if err != nil {
			return "", err
		}
		if nullable && s.Const != nil {
			return lit + ".nullable()", nil
		}
		return lit, nil
	}
	if len(s.Enum) > 0 {
		expr, hasNull, err := emitZodEnum(s.Enum)
		if err != nil {
			return "", err
		}
		if nullable && !hasNull {
			return expr + ".nullable()", nil
		}
		return expr, nil
	}
	if len(s.AllOf) > 0 {
		expr, err := emitZodSchema(s.AllOf[0], schemaNames)
		if err != nil {
			return "", err
		}
		for i := 1; i < len(s.AllOf); i++ {
			next, err := emitZodSchema(s.AllOf[i], schemaNames)
			if err != nil {
				return "", err
			}
			expr = "z.intersection(" + expr + ", " + next + ")"
		}
		if nullable {
			return expr + ".nullable()", nil
		}
		return expr, nil
	}
	if len(s.OneOf) > 0 {
		return emitZodUnion(s.OneOf, schemaNames, nullable)
	}
	if len(s.AnyOf) > 0 {
		return emitZodUnion(s.AnyOf, schemaNames, nullable)
	}

	types := s.Type.Values
	if len(types) == 0 {
		if len(s.Properties) > 0 || s.AdditionalProperties.Present {
			types = []string{"object"}
		} else if s.Items != nil {
			types = []string{"array"}
		} else {
			return "z.unknown()", nil
		}
	}

	var nonNull []string
	hasNull := false
	for _, tp := range types {
		if tp == "null" {
			hasNull = true
		} else {
			nonNull = append(nonNull, tp)
		}
	}
	if len(nonNull) == 0 {
		return "z.null()", nil
	}

	parts := make([]string, 0, len(nonNull))
	for _, tp := range nonNull {
		expr, err := emitZodSingleType(tp, s, schemaNames)
		if err != nil {
			return "", err
		}
		parts = append(parts, expr)
	}
	parts = dedupeStrings(parts)
	var expr string
	if len(parts) == 1 {
		expr = parts[0]
	} else {
		expr = "z.union([" + strings.Join(parts, ", ") + "])"
	}
	if nullable || hasNull {
		expr += ".nullable()"
	}
	return expr, nil
}

func emitZodEnum(values []any) (string, bool, error) {
	allStrings := true
	hasNull := false
	for _, v := range values {
		if v == nil {
			hasNull = true
		}
		if _, ok := v.(string); !ok {
			allStrings = false
		}
	}
	if allStrings && len(values) > 1 {
		quoted := make([]string, 0, len(values))
		for _, v := range values {
			quoted = append(quoted, strconv.Quote(v.(string)))
		}
		return "z.enum([" + strings.Join(quoted, ", ") + "])", false, nil
	}
	if len(values) == 1 {
		lit, err := emitZodLiteral(values[0])
		return lit, hasNull, err
	}
	parts := make([]string, 0, len(values))
	for _, v := range values {
		lit, err := emitZodLiteral(v)
		if err != nil {
			return "", false, err
		}
		parts = append(parts, lit)
	}
	return "z.union([" + strings.Join(parts, ", ") + "])", hasNull, nil
}

func emitZodUnion(subs []*Schema, schemaNames map[string]string, nullable bool) (string, error) {
	if len(subs) == 1 {
		expr, err := emitZodSchema(subs[0], schemaNames)
		if err != nil {
			return "", err
		}
		if nullable {
			return expr + ".nullable()", nil
		}
		return expr, nil
	}
	parts := make([]string, 0, len(subs))
	for _, sub := range subs {
		expr, err := emitZodSchema(sub, schemaNames)
		if err != nil {
			return "", err
		}
		parts = append(parts, expr)
	}
	expr := "z.union([" + strings.Join(parts, ", ") + "])"
	if nullable {
		expr += ".nullable()"
	}
	return expr, nil
}

func emitZodSingleType(tp string, s *Schema, schemaNames map[string]string) (string, error) {
	switch tp {
	case "string":
		return "z.string()", nil
	case "integer":
		return "z.number().int()", nil
	case "number":
		return "z.number()", nil
	case "boolean":
		return "z.boolean()", nil
	case "array":
		if s.Items == nil {
			return "z.array(z.unknown())", nil
		}
		item, err := emitZodSchema(s.Items, schemaNames)
		if err != nil {
			return "", err
		}
		return "z.array(" + item + ")", nil
	case "object":
		return emitZodObject(s, schemaNames)
	default:
		return "", fmt.Errorf("unsupported schema type %q", tp)
	}
}

func emitZodObject(s *Schema, schemaNames map[string]string) (string, error) {
	reqSet := make(map[string]bool, len(s.Required))
	for _, r := range s.Required {
		reqSet[r] = true
	}
	propNames := make([]string, 0, len(s.Properties))
	for k := range s.Properties {
		propNames = append(propNames, k)
	}
	sort.Strings(propNames)

	if len(propNames) == 0 {
		if s.AdditionalProperties.Present {
			if !s.AdditionalProperties.Allow {
				return "z.strictObject({})", nil
			}
			if s.AdditionalProperties.Schema != nil {
				val, err := emitZodSchema(s.AdditionalProperties.Schema, schemaNames)
				if err != nil {
					return "", err
				}
				return "z.record(z.string(), " + val + ")", nil
			}
		}
		return "z.record(z.string(), z.unknown())", nil
	}

	var b strings.Builder
	if s.AdditionalProperties.Present && !s.AdditionalProperties.Allow {
		b.WriteString("z.strictObject({\n")
	} else if s.AdditionalProperties.Present && s.AdditionalProperties.Allow && s.AdditionalProperties.Schema == nil {
		b.WriteString("z.looseObject({\n")
	} else {
		b.WriteString("z.object({\n")
	}
	for _, k := range propNames {
		expr, err := emitZodSchema(s.Properties[k], schemaNames)
		if err != nil {
			return "", fmt.Errorf("property %q: %w", k, err)
		}
		if !reqSet[k] {
			expr += ".optional()"
		}
		b.WriteString("  ")
		b.WriteString(formatPropKey(k))
		b.WriteString(": ")
		b.WriteString(expr)
		b.WriteString(",\n")
	}
	b.WriteString("})")
	if s.AdditionalProperties.Present && s.AdditionalProperties.Allow && s.AdditionalProperties.Schema != nil {
		val, err := emitZodSchema(s.AdditionalProperties.Schema, schemaNames)
		if err != nil {
			return "", err
		}
		b.WriteString(".catchall(")
		b.WriteString(val)
		b.WriteString(")")
	}
	return b.String(), nil
}

func emitZodLiteral(v any) (string, error) {
	if v == nil {
		return "z.null()", nil
	}
	lit, err := emitTSLiteral(v)
	if err != nil {
		return "", err
	}
	return "z.literal(" + lit + ")", nil
}
