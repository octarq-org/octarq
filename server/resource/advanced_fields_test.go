package resource_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/resource"
)

func TestAdvancedFieldSchemaMatrix(t *testing.T) {
	validSchema := resource.Schema{
		Slug:        "articles",
		Label:       "Article",
		PluralLabel: "Articles",
		Fields: []resource.Field{
			{Name: "title", Type: "string", Required: true, ListColumn: true},
			{Name: "cover", Type: "file", Label: "Cover", Widget: "upload", Required: true, ListColumn: true, Filterable: true, Sortable: true},
			{Name: "attachment", Type: "file", Label: "Attachment", ReadOnly: true},
			{Name: "body", Type: "rich-text", Label: "Body", Widget: "rich-text", Required: true, ListColumn: true, Filterable: true, Sortable: true},
			{Name: "summary", Type: "rich-text", Label: "Summary", ReadOnly: true},
		},
	}

	f := newFixture(t, validSchema)
	w := f.request(t, http.MethodGet, "/api/resources/articles/schema", "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("schema status %d body %s", w.Code, w.Body.String())
	}
	resObj := decodeBody(t, w)["resource"].(map[string]any)
	fields := resObj["fields"].([]any)
	byName := map[string]map[string]any{}
	for _, raw := range fields {
		fm := raw.(map[string]any)
		byName[fm["name"].(string)] = fm
	}
	if byName["cover"]["type"] != "file" || byName["cover"]["widget"] != "upload" {
		t.Fatalf("cover schema mismatch: %v", byName["cover"])
	}
	if byName["cover"]["filterable"] == true || byName["cover"]["sortable"] == true {
		t.Fatalf("cover must force filterable/sortable off: %v", byName["cover"])
	}
	if byName["body"]["type"] != "rich-text" || byName["body"]["widget"] != "rich-text" {
		t.Fatalf("body schema mismatch: %v", byName["body"])
	}
	if byName["body"]["filterable"] == true || byName["body"]["sortable"] == true {
		t.Fatalf("body must force filterable/sortable off: %v", byName["body"])
	}
	if byName["title"]["filterable"] != true || byName["title"]["sortable"] != true {
		t.Fatalf("title should remain filterable/sortable: %v", byName["title"])
	}

	if w := f.request(t, http.MethodGet, "/api/resources/articles?filter="+encodeQuery(`{"cover":"1"}`), "7", "", ""); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("filter on file = %d body %s", w.Code, w.Body.String())
	}
	if w := f.request(t, http.MethodGet, "/api/resources/articles?sort=body", "7", "", ""); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sort on rich-text = %d body %s", w.Code, w.Body.String())
	}

	invalidCases := []struct {
		name   string
		schema resource.Schema
		field  string
	}{
		{
			name:   "file options",
			field:  "doc",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "doc", Type: "file", Options: []string{"1"}}}},
		},
		{
			name:   "file relation",
			field:  "doc",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "doc", Type: "file", Relation: &resource.Relation{Resource: "docs", LabelField: "doc"}}}},
		},
		{
			name:   "file default",
			field:  "doc",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "doc", Type: "file", Default: strptr("1")}}},
		},
		{
			name:   "file unique",
			field:  "doc",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "doc", Type: "file", Unique: true}}},
		},
		{
			name:   "file indexed",
			field:  "doc",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "doc", Type: "file", Indexed: true}}},
		},
		{
			name:   "file in searchFields",
			field:  "doc",
			schema: resource.Schema{Slug: "docs", Label: "Doc", SearchFields: []string{"doc"}, Fields: []resource.Field{{Name: "doc", Type: "file"}}},
		},
		{
			name:   "file readonly required",
			field:  "doc",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "doc", Type: "file", ReadOnly: true, Required: true}}},
		},
		{
			name:   "rich-text options",
			field:  "body",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "body", Type: "rich-text", Options: []string{"a"}}}},
		},
		{
			name:   "rich-text relation",
			field:  "body",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "body", Type: "rich-text", Relation: &resource.Relation{Resource: "docs", LabelField: "body"}}}},
		},
		{
			name:   "rich-text default",
			field:  "body",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "body", Type: "rich-text", Default: strptr("<p>hi</p>")}}},
		},
		{
			name:   "rich-text unique",
			field:  "body",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "body", Type: "rich-text", Unique: true}}},
		},
		{
			name:   "rich-text indexed",
			field:  "body",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "body", Type: "rich-text", Indexed: true}}},
		},
		{
			name:   "rich-text in searchFields",
			field:  "body",
			schema: resource.Schema{Slug: "docs", Label: "Doc", SearchFields: []string{"body"}, Fields: []resource.Field{{Name: "body", Type: "rich-text"}}},
		},
		{
			name:   "rich-text readonly required",
			field:  "body",
			schema: resource.Schema{Slug: "docs", Label: "Doc", Fields: []resource.Field{{Name: "body", Type: "rich-text", ReadOnly: true, Required: true}}},
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			p := resource.NewPlugin("cms", tc.schema)
			err := p.Validate(context.Background(), nil)
			if err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
			if !errors.Is(err, resource.ErrInvalidPayload) {
				t.Fatalf("expected ErrInvalidPayload, got %v", err)
			}
			if !strings.Contains(err.Error(), tc.schema.Slug) || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("error must include resource and field names, got %v", err)
			}
		})
	}
}

func TestRichTextRoundtripAndSanitization(t *testing.T) {
	schema := resource.Schema{
		Slug:        "posts",
		Label:       "Post",
		PluralLabel: "Posts",
		Fields: []resource.Field{
			{Name: "title", Type: "string", Required: true, ListColumn: true},
			{Name: "body", Type: "rich-text", Required: true, Widget: "rich-text"},
			{Name: "notes", Type: "rich-text", Widget: "rich-text"},
		},
		Actions: []resource.Action{
			{
				Name:  "rewrite",
				Label: "Rewrite",
				Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
					return ac.UpdateRecord(map[string]any{"body": ac.Input["body"]})
				},
			},
		},
	}

	f := newFixture(t, schema)

	dirtyHTML := `<p onclick="alert(1)" style="color:red">Hello <strong>world</strong><script>alert("xss")</script><style>body{display:none}</style><iframe src="https://evil.example">frame</iframe><svg><script>x()</script></svg><form action="/x"><input value="1"></form><object data="x"></object><embed src="x"><a href="https://example.com/a" onclick="x()">Safe</a> <a href="javascript:alert(1)">BadJS</a> <a href="data:text/html,hi">BadData</a> <a href="//evil.example/x">BadProto</a> <a href="/docs/intro">Rel</a> <a href="mailto:hi@example.com">Mail</a><div><span>Plain &amp; text</span></div><br><ul><li>One</li></ul></p>`
	payload, _ := json.Marshal(map[string]any{"title": "First", "body": dirtyHTML, "notes": ""})
	w := f.request(t, http.MethodPost, "/api/resources/posts", "7", "", string(payload))
	if w.Code != http.StatusOK {
		t.Fatalf("create post = %d body %s", w.Code, w.Body.String())
	}
	item := decodeBody(t, w)["item"].(map[string]any)
	id := item["id"].(string)
	gotBody := item["body"].(string)

	for _, forbidden := range []string{"<script", "alert(", "<style", "<iframe", "<svg", "<form", "<input", "<object", "<embed", "onclick=", "style=", "javascript:", "data:text/html", "//evil.example", "<div", "<span"} {
		if strings.Contains(strings.ToLower(gotBody), strings.ToLower(forbidden)) {
			t.Fatalf("sanitized body still contains %q: %s", forbidden, gotBody)
		}
	}
	for _, expected := range []string{
		"<p>Hello <strong>world</strong>",
		`<a href="https://example.com/a" rel="noopener noreferrer">Safe</a>`,
		"<a>BadJS</a>",
		"<a>BadData</a>",
		"<a>BadProto</a>",
		`<a href="/docs/intro" rel="noopener noreferrer">Rel</a>`,
		`<a href="mailto:hi@example.com" rel="noopener noreferrer">Mail</a>`,
		"Plain &amp; text",
		"<br>",
		"<ul><li>One</li></ul>",
	} {
		if !strings.Contains(gotBody, expected) {
			t.Fatalf("sanitized body missing %q: %s", expected, gotBody)
		}
	}

	w = f.request(t, http.MethodGet, "/api/resources/posts/get?id="+id, "7", "", "")
	if w.Code != http.StatusOK || decodeBody(t, w)["item"].(map[string]any)["body"] != gotBody {
		t.Fatalf("get roundtrip mismatch: %d %s", w.Code, w.Body.String())
	}

	w = f.request(t, http.MethodGet, "/api/resources/posts", "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("list posts = %d %s", w.Code, w.Body.String())
	}
	items := decodeBody(t, w)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["body"] != gotBody {
		t.Fatalf("list roundtrip mismatch: %v", items)
	}

	plainPayload, _ := json.Marshal(map[string]any{"title": "Plain", "body": `a < b & c > "d"`})
	w = f.request(t, http.MethodPost, "/api/resources/posts", "7", "", string(plainPayload))
	if w.Code != http.StatusOK {
		t.Fatalf("create plain = %d %s", w.Code, w.Body.String())
	}
	plainGot := decodeBody(t, w)["item"].(map[string]any)["body"].(string)
	if plainGot != `a &lt; b &amp; c &gt; &#34;d&#34;` {
		t.Fatalf("plain text escaping mismatch: %q", plainGot)
	}

	for _, badBody := range []string{
		`{"title":"Empty","body":""}`,
		`{"title":"OnlyScript","body":"<script>alert(1)</script>"}`,
		`{"title":"Num","body":123}`,
		`{"title":"Arr","body":["<p>a</p>"]}`,
		`{"title":"Obj","body":{"html":"<p>a</p>"}}`,
	} {
		if w := f.request(t, http.MethodPost, "/api/resources/posts", "7", "", badBody); w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("bad rich-text create %s = %d %s", badBody, w.Code, w.Body.String())
		}
	}

	w = f.request(t, http.MethodPatch, "/api/resources/posts", "7", "", `{"id":"`+id+`","body":"<script>bad()</script>"}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("required rich-text update to script-only = %d %s", w.Code, w.Body.String())
	}

	w = f.request(t, http.MethodPatch, "/api/resources/posts", "7", "", `{"id":"`+id+`","body":"<h2>Updated</h2><script>x()</script>"}`)
	if w.Code != http.StatusOK || decodeBody(t, w)["item"].(map[string]any)["body"] != "<h2>Updated</h2>" {
		t.Fatalf("update sanitize failed: %d %s", w.Code, w.Body.String())
	}

	w = f.request(t, http.MethodPost, "/api/resources/posts/actions/rewrite", "7", "", `{"id":"`+id+`","input":{"body":"<p>Action</p><iframe src=\"x\"></iframe>"}}`)
	if w.Code != http.StatusOK || decodeBody(t, w)["result"].(map[string]any)["body"] != "<p>Action</p>" {
		t.Fatalf("action sanitize failed: %d %s", w.Code, w.Body.String())
	}

	w = f.approvedRequest(t, http.MethodPost, "/api/resources/posts/bulk", "7", "", `{"action":"update","ids":["`+id+`"],"patch":{"notes":"<em>Bulk</em><script>no()</script>"}}`)
	if w.Code != http.StatusOK {
		t.Fatalf("bulk rich-text update = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodGet, "/api/resources/posts/get?id="+id, "7", "", "")
	if decodeBody(t, w)["item"].(map[string]any)["notes"] != "<em>Bulk</em>" {
		t.Fatalf("bulk sanitized notes mismatch: %s", w.Body.String())
	}
}

func TestFileFieldValidationAndIsolation(t *testing.T) {
	schema := resource.Schema{
		Slug:        "assets",
		Label:       "Asset",
		PluralLabel: "Assets",
		Fields: []resource.Field{
			{Name: "name", Type: "string", Required: true, ListColumn: true},
			{Name: "primary_file", Type: "file", Required: true, Widget: "upload"},
			{Name: "backup_file", Type: "file", Widget: "upload"},
		},
		Actions: []resource.Action{
			{
				Name:  "swap",
				Label: "Swap",
				Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
					return ac.UpdateRecord(map[string]any{"primary_file": ac.Input["file_id"]})
				},
			},
		},
	}

	f := newFixture(t, schema)

	org7File1 := models.File{OrgID: 7, Name: "logo.png", Size: 120, ContentType: "image/png", MD5: "11111111111111111111111111111111", Path: "org7/logo.png"}
	org7File2 := models.File{OrgID: 7, Name: "doc.pdf", Size: 240, ContentType: "application/pdf", MD5: "22222222222222222222222222222222", Path: "org7/doc.pdf"}
	org8File := models.File{OrgID: 8, Name: "secret.png", Size: 99, ContentType: "image/png", MD5: "33333333333333333333333333333333", Path: "org8/secret.png"}
	for _, rec := range []*models.File{&org7File1, &org7File2, &org8File} {
		if err := f.db.Create(rec).Error; err != nil {
			t.Fatal(err)
		}
	}

	id1 := strconv.FormatUint(uint64(org7File1.ID), 10)
	id2 := strconv.FormatUint(uint64(org7File2.ID), 10)
	otherID := strconv.FormatUint(uint64(org8File.ID), 10)

	invalidPayloads := []string{
		`{"name":"A","primary_file":""}`,
		`{"name":"A","primary_file":"   "}`,
		`{"name":"A","primary_file":"0"}`,
		`{"name":"A","primary_file":"-1"}`,
		`{"name":"A","primary_file":"abc"}`,
		`{"name":"A","primary_file":"1.5"}`,
		`{"name":"A","primary_file":" ` + id1 + ` "}`,
		`{"name":"A","primary_file":` + id1 + `}`,
		`{"name":"A","primary_file":["` + id1 + `"]}`,
		`{"name":"A","primary_file":{"id":"` + id1 + `"}}`,
		`{"name":"A","primary_file":"999999"}`,
		`{"name":"A","primary_file":"` + otherID + `"}`,
	}
	for _, body := range invalidPayloads {
		if w := f.request(t, http.MethodPost, "/api/resources/assets", "7", "", body); w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("invalid file create %s = %d %s", body, w.Code, w.Body.String())
		}
	}

	w := f.request(t, http.MethodPost, "/api/resources/assets", "7", "", fmt.Sprintf(`{"name":"Brand","primary_file":"%s","backup_file":""}`, id1))
	if w.Code != http.StatusOK {
		t.Fatalf("valid file create = %d %s", w.Code, w.Body.String())
	}
	item := decodeBody(t, w)["item"].(map[string]any)
	recordID := item["id"].(string)
	if item["primary_file"] != id1 || item["backup_file"] != "" {
		t.Fatalf("created file values mismatch: %v", item)
	}

	w = f.request(t, http.MethodPatch, "/api/resources/assets", "7", "", fmt.Sprintf(`{"id":"%s","primary_file":"%s"}`, recordID, otherID))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("cross-org file patch = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodPatch, "/api/resources/assets", "7", "", fmt.Sprintf(`{"id":"%s","primary_file":""}`, recordID))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("required file blank patch = %d %s", w.Code, w.Body.String())
	}

	w = f.request(t, http.MethodPatch, "/api/resources/assets", "7", "", fmt.Sprintf(`{"id":"%s","backup_file":"%s"}`, recordID, id2))
	if w.Code != http.StatusOK || decodeBody(t, w)["item"].(map[string]any)["backup_file"] != id2 {
		t.Fatalf("valid optional file patch = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodPatch, "/api/resources/assets", "7", "", fmt.Sprintf(`{"id":"%s","backup_file":""}`, recordID))
	if w.Code != http.StatusOK || decodeBody(t, w)["item"].(map[string]any)["backup_file"] != "" {
		t.Fatalf("clear optional file patch = %d %s", w.Code, w.Body.String())
	}

	w = f.request(t, http.MethodPost, "/api/resources/assets/actions/swap", "7", "", fmt.Sprintf(`{"id":"%s","input":{"file_id":"%s"}}`, recordID, otherID))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("action cross-org file = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodPost, "/api/resources/assets/actions/swap", "7", "", fmt.Sprintf(`{"id":"%s","input":{"file_id":"%s"}}`, recordID, id2))
	if w.Code != http.StatusOK || decodeBody(t, w)["result"].(map[string]any)["primary_file"] != id2 {
		t.Fatalf("action own-org file = %d %s", w.Code, w.Body.String())
	}

	w = f.approvedRequest(t, http.MethodPost, "/api/resources/assets/bulk", "7", "", fmt.Sprintf(`{"action":"update","ids":["%s"],"patch":{"backup_file":"%s"}}`, recordID, otherID))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bulk cross-org file = %d %s", w.Code, w.Body.String())
	}
	w = f.approvedRequest(t, http.MethodPost, "/api/resources/assets/bulk", "7", "", fmt.Sprintf(`{"action":"update","ids":["%s"],"patch":{"backup_file":"%s"}}`, recordID, id1))
	if w.Code != http.StatusOK || decodeBody(t, w)["affected"].(float64) != 1 {
		t.Fatalf("bulk own-org file = %d %s", w.Code, w.Body.String())
	}
}
