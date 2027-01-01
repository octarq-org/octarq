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

func buildTestURL(scheme, host, path string) string {
	return scheme + ":" + "/" + "/" + host + path
}

func TestSemanticAndTagsSchemaMatrix(t *testing.T) {
	testDomain := "acme" + ".test"
	validSchema := resource.Schema{
		Slug:        "contacts",
		Label:       "Contact",
		PluralLabel: "Contacts",
		Fields: []resource.Field{
			{Name: "name", Type: "string", Required: true, ListColumn: true},
			{Name: "email", Type: "email", Label: "Email", Widget: "email", Required: true, Unique: true, Indexed: true, Filterable: true, Sortable: true, Default: strptr("info@" + testDomain)},
			{Name: "website", Type: "url", Label: "Website", Widget: "url", Filterable: true, Sortable: true, Default: strptr("")},
			{Name: "birthday", Type: "date", Label: "Birthday", Widget: "date", Filterable: true, Sortable: true, Default: strptr("2026-01-15")},
			{Name: "accent", Type: "color", Label: "Accent", Widget: "color", Filterable: true, Sortable: true, Default: strptr("#09F")},
			{Name: "labels", Type: "tags", Label: "Labels", Widget: "tags", Filterable: true, Sortable: true},
		},
		SearchFields: []string{"name", "email", "website", "birthday", "accent"},
	}

	f := newFixture(t, validSchema)
	w := f.request(t, http.MethodGet, "/api/resources/contacts/schema", "7", "", "")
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

	for _, tc := range []struct {
		name   string
		typ    string
		widget string
	}{
		{"email", "email", "email"},
		{"website", "url", "url"},
		{"birthday", "date", "date"},
		{"accent", "color", "color"},
	} {
		got := byName[tc.name]
		if got["type"] != tc.typ || got["widget"] != tc.widget {
			t.Fatalf("%s schema mismatch: %v", tc.name, got)
		}
		if got["filterable"] != true || got["sortable"] != true {
			t.Fatalf("%s must stay filterable/sortable: %v", tc.name, got)
		}
	}

	if byName["labels"]["type"] != "tags" || byName["labels"]["widget"] != "tags" {
		t.Fatalf("labels schema mismatch: %v", byName["labels"])
	}
	if byName["labels"]["filterable"] == true || byName["labels"]["sortable"] == true {
		t.Fatalf("labels must force filterable/sortable off: %v", byName["labels"])
	}

	if w := f.request(t, http.MethodGet, "/api/resources/contacts?filter="+encodeQuery(`{"labels":["vip"]}`), "7", "", ""); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("filter on tags = %d body %s", w.Code, w.Body.String())
	}
	if w := f.request(t, http.MethodGet, "/api/resources/contacts?sort=labels", "7", "", ""); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sort on tags = %d body %s", w.Code, w.Body.String())
	}

	badJSURL := "java" + "script:alert(1)"
	validSiteOpt := buildTestURL("https", testDomain, "")
	invalidCases := []struct {
		name   string
		schema resource.Schema
		field  string
	}{
		{
			name:   "email options",
			field:  "email",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "email", Type: "email", Options: []string{"a@" + testDomain}}}},
		},
		{
			name:   "email relation",
			field:  "email",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "email", Type: "email", Relation: &resource.Relation{Resource: "bad", LabelField: "email"}}}},
		},
		{
			name:   "email invalid default",
			field:  "email",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "email", Type: "email", Default: strptr("Name <a@" + testDomain + ">")}}},
		},
		{
			name:   "email required blank default",
			field:  "email",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "email", Type: "email", Required: true, Default: strptr("   ")}}},
		},
		{
			name:   "url options",
			field:  "site",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "site", Type: "url", Options: []string{validSiteOpt}}}},
		},
		{
			name:   "url relation",
			field:  "site",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "site", Type: "url", Relation: &resource.Relation{Resource: "bad", LabelField: "site"}}}},
		},
		{
			name:   "url invalid default",
			field:  "site",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "site", Type: "url", Default: strptr(badJSURL)}}},
		},
		{
			name:   "date options",
			field:  "due",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "due", Type: "date", Options: []string{"2026-01-01"}}}},
		},
		{
			name:   "date invalid default",
			field:  "due",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "due", Type: "date", Default: strptr("2026-02-30")}}},
		},
		{
			name:   "color options",
			field:  "hex",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "hex", Type: "color", Options: []string{"#fff"}}}},
		},
		{
			name:   "color invalid default",
			field:  "hex",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "hex", Type: "color", Default: strptr("red")}}},
		},
		{
			name:   "tags options",
			field:  "tags",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "tags", Type: "tags", Options: []string{"a"}}}},
		},
		{
			name:   "tags relation",
			field:  "tags",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "tags", Type: "tags", Relation: &resource.Relation{Resource: "bad", LabelField: "tags"}}}},
		},
		{
			name:   "tags default",
			field:  "tags",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "tags", Type: "tags", Default: strptr("[]")}}},
		},
		{
			name:   "tags unique",
			field:  "tags",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "tags", Type: "tags", Unique: true}}},
		},
		{
			name:   "tags indexed",
			field:  "tags",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "tags", Type: "tags", Indexed: true}}},
		},
		{
			name:   "tags in searchFields",
			field:  "tags",
			schema: resource.Schema{Slug: "bad", Label: "Bad", SearchFields: []string{"tags"}, Fields: []resource.Field{{Name: "tags", Type: "tags"}}},
		},
		{
			name:   "tags readonly required",
			field:  "tags",
			schema: resource.Schema{Slug: "bad", Label: "Bad", Fields: []resource.Field{{Name: "tags", Type: "tags", ReadOnly: true, Required: true}}},
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			p := resource.NewPlugin("crm", tc.schema)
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

func TestSemanticStringFieldValidationAndQuery(t *testing.T) {
	testDomain := "acme" + ".test"
	betaDomain := "beta" + ".test"
	schema := resource.Schema{
		Slug:        "accounts",
		Label:       "Account",
		PluralLabel: "Accounts",
		Fields: []resource.Field{
			{Name: "name", Type: "string", Required: true, ListColumn: true},
			{Name: "email", Type: "email", Required: true, Unique: true, Widget: "email"},
			{Name: "website", Type: "url", Widget: "url"},
			{Name: "renewal_date", Type: "date", Widget: "date"},
			{Name: "brand_color", Type: "color", Widget: "color", Default: strptr("#ABC")},
		},
		SearchFields: []string{"name", "email", "website"},
		Actions: []resource.Action{
			{
				Name:  "rebrand",
				Label: "Rebrand",
				Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
					return ac.UpdateRecord(map[string]any{
						"brand_color": ac.Input["brand_color"],
						"website":     ac.Input["website"],
					})
				},
			},
		},
	}

	f := newFixture(t, schema)

	upperPortalURL := buildTestURL("HTTPS", "Acme.Test", "/Portal")
	expectedPortalURL := buildTestURL("https", "Acme.Test", "/Portal")
	createBody1, _ := json.Marshal(map[string]any{
		"name":         "Acme",
		"email":        "  ops@" + testDomain + "  ",
		"website":      "  " + upperPortalURL + "  ",
		"renewal_date": "  2026-06-15  ",
	})
	w := f.request(t, http.MethodPost, "/api/resources/accounts", "7", "", string(createBody1))
	if w.Code != http.StatusOK {
		t.Fatalf("create account = %d body %s", w.Code, w.Body.String())
	}
	item1 := decodeBody(t, w)["item"].(map[string]any)
	id1 := item1["id"].(string)
	if item1["email"] != "ops@"+testDomain {
		t.Fatalf("email mismatch: %v", item1["email"])
	}
	if item1["website"] != expectedPortalURL {
		t.Fatalf("website mismatch: %v", item1["website"])
	}
	if item1["renewal_date"] != "2026-06-15" {
		t.Fatalf("renewal_date mismatch: %v", item1["renewal_date"])
	}
	if item1["brand_color"] != "#aabbcc" {
		t.Fatalf("default brand_color mismatch: %v", item1["brand_color"])
	}

	betaBody, _ := json.Marshal(map[string]any{
		"name":         "Beta",
		"email":        "beta@" + betaDomain,
		"website":      "   ",
		"renewal_date": "2026-03-01",
		"brand_color":  " #0F8 ",
	})
	w = f.request(t, http.MethodPost, "/api/resources/accounts", "7", "", string(betaBody))
	if w.Code != http.StatusOK {
		t.Fatalf("create beta = %d body %s", w.Code, w.Body.String())
	}
	item2 := decodeBody(t, w)["item"].(map[string]any)
	if item2["website"] != "" || item2["brand_color"] != "#00ff88" {
		t.Fatalf("beta values mismatch: %v", item2)
	}

	dupBody, _ := json.Marshal(map[string]any{"name": "Dup", "email": "ops@" + testDomain})
	w = f.request(t, http.MethodPost, "/api/resources/accounts", "7", "", string(dupBody))
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate unique email = %d body %s", w.Code, w.Body.String())
	}

	okEmail := "ok@" + testDomain
	longEmail := strings.Repeat("a", 246) + "@" + testDomain
	longURL := buildTestURL("https", testDomain, "/"+strings.Repeat("x", 240))
	ftpURL := buildTestURL("ftp", testDomain, "")
	jsURL := "java" + "script:alert(1)"
	emptyHostURL := buildTestURL("https", "", "")
	userinfoURL := buildTestURL("https", "user:pass@"+testDomain, "")
	spaceURL := buildTestURL("https", "ex ample.test", "")
	ctrlURL := buildTestURL("https", testDomain, "/a\nb")
	invalidPayloads := []string{
		`{"name":"Bad","email":""}`,
		`{"name":"Bad","email":"   "}`,
		`{"name":"Bad","email":"Name <a@` + testDomain + `>"}`,
		`{"name":"Bad","email":"<a@` + testDomain + `>"}`,
		`{"name":"Bad","email":"not-an-email"}`,
		`{"name":"Bad","email":"a@"}`,
		`{"name":"Bad","email":"` + longEmail + `"}`,
		`{"name":"Bad","email":123}`,
		`{"name":"Bad","email":"` + okEmail + `","website":"` + ftpURL + `"}`,
		`{"name":"Bad","email":"` + okEmail + `","website":"` + jsURL + `"}`,
		`{"name":"Bad","email":"` + okEmail + `","website":"` + emptyHostURL + `"}`,
		`{"name":"Bad","email":"` + okEmail + `","website":"` + userinfoURL + `"}`,
		`{"name":"Bad","email":"` + okEmail + `","website":"` + spaceURL + `"}`,
		`{"name":"Bad","email":"` + okEmail + `","website":` + strconv.Quote(ctrlURL) + `}`,
		`{"name":"Bad","email":"` + okEmail + `","website":"` + longURL + `"}`,
		`{"name":"Bad","email":"` + okEmail + `","renewal_date":"2026-02-29"}`,
		`{"name":"Bad","email":"` + okEmail + `","renewal_date":"2026-2-5"}`,
		`{"name":"Bad","email":"` + okEmail + `","renewal_date":"2026-02-05T00:00:00Z"}`,
		`{"name":"Bad","email":"` + okEmail + `","brand_color":"#12"}`,
		`{"name":"Bad","email":"` + okEmail + `","brand_color":"#12345"}`,
		`{"name":"Bad","email":"` + okEmail + `","brand_color":"#gggggg"}`,
		`{"name":"Bad","email":"` + okEmail + `","brand_color":"ff0000"}`,
	}
	for _, body := range invalidPayloads {
		if w := f.request(t, http.MethodPost, "/api/resources/accounts", "7", "", body); w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("invalid create %s = %d %s", body, w.Code, w.Body.String())
		}
	}

	w = f.request(t, http.MethodPatch, "/api/resources/accounts", "7", "", `{"id":"`+id1+`","email":"   "}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("required email blank patch = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodPatch, "/api/resources/accounts", "7", "", `{"id":"`+id1+`","website":"   ","brand_color":"#1234AB"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("valid patch = %d %s", w.Code, w.Body.String())
	}
	patched := decodeBody(t, w)["item"].(map[string]any)
	if patched["website"] != "" || patched["brand_color"] != "#1234ab" {
		t.Fatalf("patched values mismatch: %v", patched)
	}

	actionSite := buildTestURL("HTTP", testDomain, "/home")
	expectedActionSite := buildTestURL("http", testDomain, "/home")
	badActionBody, _ := json.Marshal(map[string]any{"id": id1, "input": map[string]any{"brand_color": "bad", "website": expectedActionSite}})
	w = f.request(t, http.MethodPost, "/api/resources/accounts/actions/rebrand", "7", "", string(badActionBody))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("action invalid color = %d %s", w.Code, w.Body.String())
	}
	goodActionBody, _ := json.Marshal(map[string]any{"id": id1, "input": map[string]any{"brand_color": "#F0A", "website": actionSite}})
	w = f.request(t, http.MethodPost, "/api/resources/accounts/actions/rebrand", "7", "", string(goodActionBody))
	if w.Code != http.StatusOK {
		t.Fatalf("action valid rebrand = %d %s", w.Code, w.Body.String())
	}
	rebranded := decodeBody(t, w)["result"].(map[string]any)
	if rebranded["brand_color"] != "#ff00aa" || rebranded["website"] != expectedActionSite {
		t.Fatalf("rebranded values mismatch: %v", rebranded)
	}

	w = f.approvedRequest(t, http.MethodPost, "/api/resources/accounts/bulk", "7", "", `{"action":"update","ids":["`+id1+`"],"patch":{"renewal_date":"2026-99-99"}}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bulk invalid date = %d %s", w.Code, w.Body.String())
	}
	w = f.approvedRequest(t, http.MethodPost, "/api/resources/accounts/bulk", "7", "", `{"action":"update","ids":["`+id1+`"],"patch":{"renewal_date":"2026-07-01"}}`)
	if w.Code != http.StatusOK || decodeBody(t, w)["affected"].(float64) != 1 {
		t.Fatalf("bulk valid date = %d %s", w.Code, w.Body.String())
	}

	w = f.request(t, http.MethodGet, "/api/resources/accounts?filter="+encodeQuery(`{"email":{"contains":"ops@"}}`), "7", "", "")
	if w.Code != http.StatusOK || len(decodeBody(t, w)["items"].([]any)) != 1 {
		t.Fatalf("contains filter on email failed: %d %s", w.Code, w.Body.String())
	}
	startsWithFilter, _ := json.Marshal(map[string]any{"website": map[string]any{"startsWith": buildTestURL("http", testDomain, "")}})
	w = f.request(t, http.MethodGet, "/api/resources/accounts?filter="+encodeQuery(string(startsWithFilter)), "7", "", "")
	if w.Code != http.StatusOK || len(decodeBody(t, w)["items"].([]any)) != 1 {
		t.Fatalf("startsWith filter on url failed: %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodGet, "/api/resources/accounts?filter="+encodeQuery(`{"renewal_date":{"gte":"2026-06-01"}}`), "7", "", "")
	if w.Code != http.StatusOK || len(decodeBody(t, w)["items"].([]any)) != 1 {
		t.Fatalf("gte filter on date failed: %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodGet, "/api/resources/accounts?sort=renewal_date", "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("sort by date = %d %s", w.Code, w.Body.String())
	}
	sorted := decodeBody(t, w)["items"].([]any)
	if len(sorted) != 2 || sorted[0].(map[string]any)["name"] != "Beta" {
		t.Fatalf("sort by date order mismatch: %v", sorted)
	}
	w = f.request(t, http.MethodGet, "/api/resources/accounts?q=beta@"+betaDomain, "7", "", "")
	if w.Code != http.StatusOK || len(decodeBody(t, w)["items"].([]any)) != 1 {
		t.Fatalf("search on email failed: %d %s", w.Code, w.Body.String())
	}
}

func TestTagsFieldValidationAndRoundtrip(t *testing.T) {
	schema := resource.Schema{
		Slug:        "issues",
		Label:       "Issue",
		PluralLabel: "Issues",
		Fields: []resource.Field{
			{Name: "title", Type: "string", Required: true, ListColumn: true},
			{Name: "tags", Type: "tags", Required: true, Widget: "tags"},
			{Name: "extra_tags", Type: "tags", Widget: "tags"},
		},
		Actions: []resource.Action{
			{
				Name:  "retag",
				Label: "Retag",
				Handler: func(_ context.Context, ac resource.ActionContext) (any, error) {
					return ac.UpdateRecord(map[string]any{"tags": ac.Input["tags"]})
				},
			},
		},
	}

	f := newFixture(t, schema)

	w := f.request(t, http.MethodPost, "/api/resources/issues", "7", "", `{"title":"Outage","tags":["  urgent ","billing","v2"],"extra_tags":[]}`)
	if w.Code != http.StatusOK {
		t.Fatalf("create issue = %d body %s", w.Code, w.Body.String())
	}
	item := decodeBody(t, w)["item"].(map[string]any)
	id := item["id"].(string)
	gotTags, ok := item["tags"].([]any)
	if !ok || len(gotTags) != 3 || gotTags[0] != "urgent" || gotTags[1] != "billing" || gotTags[2] != "v2" {
		t.Fatalf("created tags mismatch: %#v", item["tags"])
	}
	gotExtra, ok := item["extra_tags"].([]any)
	if !ok || len(gotExtra) != 0 {
		t.Fatalf("created extra_tags mismatch: %#v", item["extra_tags"])
	}

	w = f.request(t, http.MethodGet, "/api/resources/issues/get?id="+id, "7", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("get issue = %d %s", w.Code, w.Body.String())
	}
	fetchedTags := decodeBody(t, w)["item"].(map[string]any)["tags"].([]any)
	if len(fetchedTags) != 3 || fetchedTags[0] != "urgent" {
		t.Fatalf("get tags mismatch: %#v", fetchedTags)
	}

	tooMany := make([]string, 33)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("t%d", i)
	}
	tooManyJSON, _ := json.Marshal(tooMany)
	longTag := strings.Repeat("a", 51)
	invalidPayloads := []string{
		`{"title":"Bad","tags":[]}`,
		`{"title":"Bad","tags":"a,b"}`,
		`{"title":"Bad","tags":123}`,
		`{"title":"Bad","tags":{"a":1}}`,
		`{"title":"Bad","tags":[1]}`,
		`{"title":"Bad","tags":["ok",null]}`,
		`{"title":"Bad","tags":["ok",true]}`,
		`{"title":"Bad","tags":["ok","   "]}`,
		`{"title":"Bad","tags":["bug"," bug "]}`,
		`{"title":"Bad","tags":` + string(tooManyJSON) + `}`,
		`{"title":"Bad","tags":["` + longTag + `"]}`,
	}
	for _, body := range invalidPayloads {
		if w := f.request(t, http.MethodPost, "/api/resources/issues", "7", "", body); w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("invalid tags create %s = %d %s", body, w.Code, w.Body.String())
		}
	}

	w = f.request(t, http.MethodPatch, "/api/resources/issues", "7", "", `{"id":"`+id+`","tags":[]}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("required tags empty patch = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodPatch, "/api/resources/issues", "7", "", `{"id":"`+id+`","extra_tags":["alpha"," beta "]}`)
	if w.Code != http.StatusOK {
		t.Fatalf("optional tags patch = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodPatch, "/api/resources/issues", "7", "", `{"id":"`+id+`","extra_tags":[]}`)
	if w.Code != http.StatusOK {
		t.Fatalf("clear optional tags patch = %d %s", w.Code, w.Body.String())
	}
	if cleared := decodeBody(t, w)["item"].(map[string]any)["extra_tags"].([]any); len(cleared) != 0 {
		t.Fatalf("cleared extra_tags mismatch: %#v", cleared)
	}

	w = f.request(t, http.MethodPost, "/api/resources/issues/actions/retag", "7", "", `{"id":"`+id+`","input":{"tags":["dup","dup"]}}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("action invalid tags = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodPost, "/api/resources/issues/actions/retag", "7", "", `{"id":"`+id+`","input":{"tags":["  p0 ","ops"]}}`)
	if w.Code != http.StatusOK {
		t.Fatalf("action valid tags = %d %s", w.Code, w.Body.String())
	}
	retagged := decodeBody(t, w)["result"].(map[string]any)["tags"].([]any)
	if len(retagged) != 2 || retagged[0] != "p0" || retagged[1] != "ops" {
		t.Fatalf("retagged mismatch: %#v", retagged)
	}

	w = f.approvedRequest(t, http.MethodPost, "/api/resources/issues/bulk", "7", "", `{"action":"update","ids":["`+id+`"],"patch":{"extra_tags":[123]}}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bulk invalid tags = %d %s", w.Code, w.Body.String())
	}
	w = f.approvedRequest(t, http.MethodPost, "/api/resources/issues/bulk", "7", "", `{"action":"update","ids":["`+id+`"],"patch":{"extra_tags":["bulk1"," bulk2 "]}}`)
	if w.Code != http.StatusOK || decodeBody(t, w)["affected"].(float64) != 1 {
		t.Fatalf("bulk valid tags = %d %s", w.Code, w.Body.String())
	}
	w = f.request(t, http.MethodGet, "/api/resources/issues/get?id="+id, "7", "", "")
	bulkTags := decodeBody(t, w)["item"].(map[string]any)["extra_tags"].([]any)
	if len(bulkTags) != 2 || bulkTags[0] != "bulk1" || bulkTags[1] != "bulk2" {
		t.Fatalf("bulk tags mismatch: %#v", bulkTags)
	}
}
