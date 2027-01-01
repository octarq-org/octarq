package resource

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	fieldTypeFile     = "file"
	fieldTypeRichText = "rich-text"
	widgetUpload      = "upload"
	widgetRichText    = "rich-text"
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

func isAdvancedFieldType(t string) bool {
	return t == fieldTypeFile || t == fieldTypeRichText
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
