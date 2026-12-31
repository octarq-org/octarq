package codegen

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

func splitWords(s string) []string {
	var words []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}
	runes := []rune(s)
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if len(cur) > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return words
}

func toPascalCase(s string) string {
	words := splitWords(s)
	if len(words) == 0 {
		return "Schema"
	}
	var b strings.Builder
	for _, w := range words {
		rs := []rune(strings.ToLower(w))
		rs[0] = unicode.ToUpper(rs[0])
		b.WriteString(string(rs))
	}
	out := b.String()
	if unicode.IsDigit(rune(out[0])) {
		return "T" + out
	}
	return out
}

func toCamelCase(s string) string {
	pascal := toPascalCase(s)
	rs := []rune(pascal)
	if len(rs) == 0 {
		return "op"
	}
	rs[0] = unicode.ToLower(rs[0])
	out := string(rs)
	if isTSReserved(out) {
		return out + "Op"
	}
	return out
}

func opBaseName(method, path, operationID string) string {
	if id := strings.TrimSpace(operationID); id != "" {
		return toCamelCase(id)
	}
	cleaned := strings.ReplaceAll(path, "{", " by ")
	cleaned = strings.ReplaceAll(cleaned, "}", " ")
	return toCamelCase(strings.ToLower(method) + " " + cleaned)
}

func uniqueIdent(base string, used map[string]int) string {
	n := used[base]
	used[base] = n + 1
	if n == 0 {
		return base
	}
	return base + strconv.Itoa(n+1)
}

func resolveRefName(ref string, schemaNames map[string]string) (string, error) {
	const prefix = "#/components/schemas/"
	if !strings.HasPrefix(ref, prefix) {
		return "", fmt.Errorf("unsupported $ref %q (only local #/components/schemas/ refs are supported)", ref)
	}
	raw := strings.TrimPrefix(ref, prefix)
	raw = strings.ReplaceAll(raw, "~1", "/")
	raw = strings.ReplaceAll(raw, "~0", "~")
	name, ok := schemaNames[raw]
	if !ok {
		return "", fmt.Errorf("unresolved $ref %q: schema %q not found in components.schemas", ref, raw)
	}
	return name, nil
}

func formatPropKey(k string) string {
	if isValidTSIdent(k) {
		return k
	}
	return strconv.Quote(k)
}

func formatMemberAccess(obj, k string) string {
	if isValidTSIdent(k) {
		return obj + "." + k
	}
	return obj + "[" + strconv.Quote(k) + "]"
}

func isValidTSIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !unicode.IsLetter(r) && r != '_' && r != '$' {
				return false
			}
		} else {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '$' {
				return false
			}
		}
	}
	return true
}

func isTSReserved(s string) bool {
	switch s {
	case "break", "case", "catch", "class", "const", "continue", "debugger", "default",
		"delete", "do", "else", "enum", "export", "extends", "false", "finally", "for",
		"function", "if", "import", "in", "instanceof", "new", "null", "return", "super",
		"switch", "this", "throw", "true", "try", "typeof", "var", "void", "while", "with",
		"yield", "let", "static", "implements", "interface", "package", "private", "protected",
		"public":
		return true
	}
	return false
}
