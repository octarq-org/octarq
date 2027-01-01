package resource

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	fieldTypeFile     = "file"
	fieldTypeRichText = "rich-text"
	fieldTypeEmail    = "email"
	fieldTypeURL      = "url"
	fieldTypeDate     = "date"
	fieldTypeColor    = "color"
	fieldTypeTags     = "tags"
	widgetUpload      = "upload"
	widgetRichText    = "rich-text"
	widgetEmail       = "email"
	widgetURL         = "url"
	widgetDate        = "date"
	widgetColor       = "color"
	widgetTags        = "tags"
	maxEmailLen       = 254
	maxURLLen         = 255
	maxTagsCount      = 32
	maxTagRunes       = 50
)

var allowedRichTextTags = map[string]bool{
	"p":          true,
	"br":         true,
	"strong":     true,
	"b":          true,
	"em":         true,
	"i":          true,
	"u":          true,
	"s":          true,
	"ul":         true,
	"ol":         true,
	"li":         true,
	"a":          true,
	"code":       true,
	"pre":        true,
	"blockquote": true,
	"h1":         true,
	"h2":         true,
	"h3":         true,
	"h4":         true,
}

var dropSubtreeTags = map[string]bool{
	"script":   true,
	"style":    true,
	"iframe":   true,
	"svg":      true,
	"form":     true,
	"input":    true,
	"object":   true,
	"embed":    true,
	"noscript": true,
	"template": true,
	"math":     true,
}

func isStringSemanticFieldType(t string) bool {
	return t == fieldTypeEmail || t == fieldTypeURL || t == fieldTypeDate || t == fieldTypeColor
}

func isRestrictedAdvancedFieldType(t string) bool {
	return t == fieldTypeFile || t == fieldTypeRichText || t == fieldTypeTags
}

func isAdvancedFieldType(t string) bool {
	return isRestrictedAdvancedFieldType(t) || isStringSemanticFieldType(t)
}

func isStringBackedFieldType(t string) bool {
	return t == "string" || t == "text" || isStringSemanticFieldType(t)
}

func isHexColorDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func normalizeSemanticString(fieldType string, required bool, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		if required {
			return "", fmt.Errorf("%w: is required", ErrInvalidPayload)
		}
		return "", nil
	}
	switch fieldType {
	case fieldTypeEmail:
		if len(trimmed) > maxEmailLen {
			return "", fmt.Errorf("%w: email exceeds %d characters", ErrInvalidPayload, maxEmailLen)
		}
		addr, err := mail.ParseAddress(trimmed)
		if err != nil || addr == nil || addr.Name != "" || addr.Address != trimmed {
			return "", fmt.Errorf("%w: invalid email address", ErrInvalidPayload)
		}
		at := strings.LastIndexByte(trimmed, '@')
		if at <= 0 || at >= len(trimmed)-1 || strings.TrimSpace(trimmed[at+1:]) == "" {
			return "", fmt.Errorf("%w: invalid email address", ErrInvalidPayload)
		}
		return trimmed, nil
	case fieldTypeURL:
		if utf8.RuneCountInString(trimmed) > maxURLLen {
			return "", fmt.Errorf("%w: url exceeds %d characters", ErrInvalidPayload, maxURLLen)
		}
		for _, r := range trimmed {
			if r <= 0x20 || r == 0x7f || unicode.IsSpace(r) || unicode.IsControl(r) {
				return "", fmt.Errorf("%w: url must not contain whitespace or control characters", ErrInvalidPayload)
			}
		}
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return "", fmt.Errorf("%w: invalid url", ErrInvalidPayload)
		}
		scheme := strings.ToLower(parsed.Scheme)
		if scheme != "http" && scheme != "https" {
			return "", fmt.Errorf("%w: url scheme must be http or https", ErrInvalidPayload)
		}
		if parsed.Host == "" || parsed.Hostname() == "" {
			return "", fmt.Errorf("%w: url must include a host", ErrInvalidPayload)
		}
		if parsed.User != nil {
			return "", fmt.Errorf("%w: url must not include userinfo", ErrInvalidPayload)
		}
		return scheme + trimmed[len(parsed.Scheme):], nil
	case fieldTypeDate:
		parsed, err := time.Parse("2006-01-02", trimmed)
		if err != nil || parsed.Format("2006-01-02") != trimmed {
			return "", fmt.Errorf("%w: date must use YYYY-MM-DD", ErrInvalidPayload)
		}
		return trimmed, nil
	case fieldTypeColor:
		if len(trimmed) != 4 && len(trimmed) != 7 {
			return "", fmt.Errorf("%w: color must use #RGB or #RRGGBB", ErrInvalidPayload)
		}
		if trimmed[0] != '#' {
			return "", fmt.Errorf("%w: color must use #RGB or #RRGGBB", ErrInvalidPayload)
		}
		for i := 1; i < len(trimmed); i++ {
			if !isHexColorDigit(trimmed[i]) {
				return "", fmt.Errorf("%w: color must use #RGB or #RRGGBB", ErrInvalidPayload)
			}
		}
		lower := strings.ToLower(trimmed)
		if len(lower) == 4 {
			return "#" + string([]byte{lower[1], lower[1], lower[2], lower[2], lower[3], lower[3]}), nil
		}
		return lower, nil
	default:
		return trimmed, nil
	}
}

func normalizeTags(rawJSON string, required bool) (string, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if !strings.HasPrefix(trimmed, "[") {
		return "", fmt.Errorf("%w: must be a JSON array of strings", ErrInvalidPayload)
	}
	var elems []json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &elems); err != nil {
		return "", fmt.Errorf("%w: must be a JSON array of strings", ErrInvalidPayload)
	}
	if len(elems) > maxTagsCount {
		return "", fmt.Errorf("%w: at most %d tags are allowed", ErrInvalidPayload, maxTagsCount)
	}
	seen := make(map[string]bool, len(elems))
	out := make([]string, 0, len(elems))
	for _, elem := range elems {
		elemTrimmed := bytes.TrimSpace(elem)
		if !bytes.HasPrefix(elemTrimmed, []byte{'"'}) {
			return "", fmt.Errorf("%w: every tag must be a string", ErrInvalidPayload)
		}
		var s string
		if err := json.Unmarshal(elemTrimmed, &s); err != nil {
			return "", fmt.Errorf("%w: every tag must be a string", ErrInvalidPayload)
		}
		tag := strings.TrimSpace(s)
		if tag == "" {
			return "", fmt.Errorf("%w: tags cannot contain blank values", ErrInvalidPayload)
		}
		if utf8.RuneCountInString(tag) > maxTagRunes {
			return "", fmt.Errorf("%w: each tag must be at most %d characters", ErrInvalidPayload, maxTagRunes)
		}
		if seen[tag] {
			return "", fmt.Errorf("%w: duplicate tag %q", ErrInvalidPayload, tag)
		}
		seen[tag] = true
		out = append(out, tag)
	}
	if len(out) == 0 && required {
		return "", fmt.Errorf("%w: is required", ErrInvalidPayload)
	}
	encoded, err := json.Marshal(out)
	if err != nil {
		return "", fmt.Errorf("%w: invalid tags", ErrInvalidPayload)
	}
	return string(encoded), nil
}

func sanitizeRichText(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	ctxNode := &html.Node{
		Type:     html.ElementNode,
		DataAtom: atom.Div,
		Data:     "div",
	}
	nodes, err := html.ParseFragment(strings.NewReader(raw), ctxNode)
	if err != nil {
		return "", fmt.Errorf("%w: invalid html", ErrInvalidPayload)
	}
	var b strings.Builder
	for _, n := range nodes {
		writeSanitizedNode(&b, n)
	}
	return b.String(), nil
}

func writeSanitizedNode(b *strings.Builder, n *html.Node) {
	switch n.Type {
	case html.TextNode:
		b.WriteString(html.EscapeString(n.Data))
	case html.ElementNode:
		tag := strings.ToLower(n.Data)
		if dropSubtreeTags[tag] {
			return
		}
		if !allowedRichTextTags[tag] {
			for child := n.FirstChild; child != nil; child = child.NextSibling {
				writeSanitizedNode(b, child)
			}
			return
		}
		if tag == "br" {
			b.WriteString("<br>")
			return
		}
		b.WriteByte('<')
		b.WriteString(tag)
		if tag == "a" {
			if href, ok := findSafeHref(n.Attr); ok {
				b.WriteString(` href="`)
				b.WriteString(html.EscapeString(href))
				b.WriteString(`" rel="noopener noreferrer"`)
			}
		}
		b.WriteByte('>')
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			writeSanitizedNode(b, child)
		}
		b.WriteString("</")
		b.WriteString(tag)
		b.WriteByte('>')
	}
}

func findSafeHref(attrs []html.Attribute) (string, bool) {
	for _, attr := range attrs {
		if !strings.EqualFold(attr.Key, "href") {
			continue
		}
		u := strings.TrimSpace(attr.Val)
		if isSafeHref(u) {
			return u, true
		}
		return "", false
	}
	return "", false
}

func isSafeHref(u string) bool {
	if u == "" {
		return false
	}
	for _, r := range u {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	if strings.HasPrefix(u, "/") {
		return !strings.HasPrefix(u, "//") && !strings.HasPrefix(u, `/\`)
	}
	lower := strings.ToLower(u)
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "mailto:")
}

func parsePositiveFileID(raw string) (uint, error) {
	if raw == "" {
		return 0, fmt.Errorf("%w: file id must be a positive integer string", ErrInvalidPayload)
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return 0, fmt.Errorf("%w: file id must be a positive base-10 integer string", ErrInvalidPayload)
		}
	}
	parsed, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || parsed == 0 || parsed > uint64(^uint(0)) {
		return 0, fmt.Errorf("%w: file id must be a positive base-10 integer string", ErrInvalidPayload)
	}
	return uint(parsed), nil
}
