package resource_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/octarq-org/octarq/server/resource"
)

func TestListFilterInAndBuiltinID(t *testing.T) {
	f := newFixture(t)
	a := f.create(t, "7", `{"name":"Acme","code":"A-1","status":"active","seats":12,"score":8.5,"vip":true}`)
	b := f.create(t, "7", `{"name":"Beta","code":"B-2","status":"paused","seats":3,"score":2,"vip":false}`)
	c := f.create(t, "7", `{"name":"Gamma","code":"G-3","status":"active","seats":50,"score":9,"vip":true}`)
	other := f.create(t, "8", `{"name":"Other","code":"O-4","status":"active","seats":12,"vip":true}`)

	idA := a["id"].(string)
	idB := b["id"].(string)
	idC := c["id"].(string)
	idOther := other["id"].(string)

	listFiltered := func(org string, filterObj map[string]any, extra string) map[string]any {
		t.Helper()
		raw, err := json.Marshal(filterObj)
		if err != nil {
			t.Fatal(err)
		}
		path := "/api/resources/customers?filter=" + url.QueryEscape(string(raw))
		if extra != "" {
			path += "&" + extra
		}
		w := f.request(t, http.MethodGet, path, org, "", "")
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s status=%d body=%s", path, w.Code, w.Body.String())
		}
		return decodeBody(t, w)
	}

	out := listFiltered("7", map[string]any{"id": idA}, "")
	if int(out["total"].(float64)) != 1 || len(out["items"].([]any)) != 1 {
		t.Fatalf("id eq shorthand = %v", out)
	}
	if out["items"].([]any)[0].(map[string]any)["id"] != idA {
		t.Fatalf("id eq shorthand wrong item = %v", out)
	}

	out = listFiltered("7", map[string]any{"id": map[string]any{"eq": idB}}, "")
	if int(out["total"].(float64)) != 1 || out["items"].([]any)[0].(map[string]any)["name"] != "Beta" {
		t.Fatalf("id eq object = %v", out)
	}

	out = listFiltered("7", map[string]any{"id": map[string]any{"ne": idB}}, "")
	if int(out["total"].(float64)) != 2 || len(out["items"].([]any)) != 2 {
		t.Fatalf("id ne = %v", out)
	}

	out = listFiltered("7", map[string]any{"id": idOther}, "")
	if int(out["total"].(float64)) != 0 || len(out["items"].([]any)) != 0 {
		t.Fatalf("cross-tenant id eq should return 0 rows: %v", out)
	}

	out = listFiltered("7", map[string]any{"id": map[string]any{"in": []string{idA, idC, idA, idOther}}}, "page=1&pageSize=1&sort=name")
	if int(out["total"].(float64)) != 2 || len(out["items"].([]any)) != 1 {
		t.Fatalf("id in tenant 7 pagination = %v", out)
	}
	if out["items"].([]any)[0].(map[string]any)["id"] != idA {
		t.Fatalf("id in tenant 7 first page item = %v", out)
	}

	out = listFiltered("7", map[string]any{"id": map[string]any{"in": []string{idA, idC, idOther}}}, "sort=name")
	items := out["items"].([]any)
	if int(out["total"].(float64)) != 2 || len(items) != 2 {
		t.Fatalf("id in tenant 7 = %v", out)
	}
	for _, rawItem := range items {
		gotID := rawItem.(map[string]any)["id"].(string)
		if gotID == idOther {
			t.Fatalf("id in leaked other tenant record %s", idOther)
		}
	}

	out = listFiltered("8", map[string]any{"id": map[string]any{"in": []string{idA, idOther}}}, "")
	if int(out["total"].(float64)) != 1 || out["items"].([]any)[0].(map[string]any)["id"] != idOther {
		t.Fatalf("id in tenant 8 = %v", out)
	}

	out = listFiltered("7", map[string]any{"status": map[string]any{"in": []string{"paused", "paused"}}}, "")
	if int(out["total"].(float64)) != 1 || out["items"].([]any)[0].(map[string]any)["id"] != idB {
		t.Fatalf("status in paused = %v", out)
	}

	out = listFiltered("7", map[string]any{"status": map[string]any{"in": []string{"active", "paused"}}}, "page=1&pageSize=2")
	if int(out["total"].(float64)) != 3 || len(out["items"].([]any)) != 2 {
		t.Fatalf("status in both pagination = %v", out)
	}

	out = listFiltered("7", map[string]any{"seats": map[string]any{"in": []int{3, 50, 3}}}, "")
	if int(out["total"].(float64)) != 2 || len(out["items"].([]any)) != 2 {
		t.Fatalf("seats in = %v", out)
	}

	out = listFiltered("7", map[string]any{"vip": map[string]any{"in": []bool{false}}}, "")
	if int(out["total"].(float64)) != 1 || out["items"].([]any)[0].(map[string]any)["id"] != idB {
		t.Fatalf("vip in false = %v", out)
	}

	out = listFiltered("7", map[string]any{"vip": map[string]any{"in": []bool{true, false}}}, "")
	if int(out["total"].(float64)) != 3 {
		t.Fatalf("vip in both = %v", out)
	}

	wSchema := f.request(t, http.MethodGet, "/api/resources/customers/schema", "7", "", "")
	if wSchema.Code != http.StatusOK {
		t.Fatalf("schema status = %d", wSchema.Code)
	}
	schemaFields := decodeBody(t, wSchema)["resource"].(map[string]any)["fields"].([]any)
	for _, rawField := range schemaFields {
		if rawField.(map[string]any)["name"] == "id" {
			t.Fatalf("id must not be added to public schema fields")
		}
	}
}

func TestListFilterInSemanticFields(t *testing.T) {
	schema := resource.Schema{
		Slug:        "bills",
		Label:       "Bill",
		PluralLabel: "Bills",
		Fields: []resource.Field{
			{Name: "code", Type: "string", Required: true, ListColumn: true},
			{Name: "amount", Type: "decimal", Required: true, Filterable: true},
			{Name: "due_date", Type: "date", Filterable: true},
			{Name: "tag_color", Type: "color", Filterable: true},
		},
	}
	f := newFixture(t, schema)
	for _, body := range []string{
		`{"code":"B1","amount":"10.50","due_date":"2026-05-01","tag_color":"#09F"}`,
		`{"code":"B2","amount":"25.00","due_date":"2026-06-01","tag_color":"#112233"}`,
		`{"code":"B3","amount":"99.99","due_date":"2026-07-01","tag_color":"#abcdef"}`,
	} {
		w := f.request(t, http.MethodPost, "/api/resources/bills", "7", "", body)
		if w.Code != http.StatusOK {
			t.Fatalf("create bill %s = %d %s", body, w.Code, w.Body.String())
		}
	}

	for _, tc := range []struct {
		filter string
		want   int
	}{
		{`{"amount":{"in":["+0010.500","10.5","25.00"]}}`, 2},
		{`{"due_date":{"in":["2026-05-01","2026-07-01"]}}`, 2},
		{`{"tag_color":{"in":["#09F","#0099ff"]}}`, 1},
	} {
		w := f.request(t, http.MethodGet, "/api/resources/bills?filter="+url.QueryEscape(tc.filter), "7", "", "")
		if w.Code != http.StatusOK {
			t.Fatalf("filter %s status=%d body=%s", tc.filter, w.Code, w.Body.String())
		}
		out := decodeBody(t, w)
		if int(out["total"].(float64)) != tc.want {
			t.Fatalf("filter %s total=%v want %d", tc.filter, out["total"], tc.want)
		}
	}

	for _, bad := range []string{
		`{"amount":{"in":["1e5"]}}`,
		`{"due_date":{"in":["2026-02-30"]}}`,
		`{"tag_color":{"in":["red"]}}`,
	} {
		w := f.request(t, http.MethodGet, "/api/resources/bills?filter="+url.QueryEscape(bad), "7", "", "")
		if w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("invalid semantic filter %s status=%d want 422 body=%s", bad, w.Code, w.Body.String())
		}
	}
}

func TestListFilterInAndIDValidationErrors(t *testing.T) {
	f := newFixture(t)
	tooManyStrings := make([]string, 101)
	for i := range tooManyStrings {
		tooManyStrings[i] = fmt.Sprintf("v-%d", i)
	}
	tooManyStatusJSON, _ := json.Marshal(map[string]any{"status": map[string]any{"in": tooManyStrings}})
	tooManyIDJSON, _ := json.Marshal(map[string]any{"id": map[string]any{"in": tooManyStrings}})

	invalidFilters := []string{
		`{"status":{"in":[]}}`,
		`{"status":{"in":"active"}}`,
		`{"status":{"in":123}}`,
		`{"status":{"in":null}}`,
		`{"status":{"in":["active",null]}}`,
		`{"status":{"in":[["active"]]}}`,
		`{"status":{"in":[{"a":1}]}}`,
		`{"status":{"in":["active",123]}}`,
		`{"seats":{"in":[12,"abc"]}}`,
		`{"vip":{"in":[true,"false"]}}`,
		`{"status":{"unknown":["active"]}}`,
		string(tooManyStatusJSON),
		string(tooManyIDJSON),
		`{"id":""}`,
		`{"id":"   "}`,
		`{"id":null}`,
		`{"id":123}`,
		`{"id":true}`,
		`{"id":["a"]}`,
		`{"id":{}}`,
		`{"id":{"eq":""}}`,
		`{"id":{"eq":null}}`,
		`{"id":{"eq":123}}`,
		`{"id":{"ne":""}}`,
		`{"id":{"ne":null}}`,
		`{"id":{"in":[]}}`,
		`{"id":{"in":"a"}}`,
		`{"id":{"in":[null]}}`,
		`{"id":{"in":[""]}}`,
		`{"id":{"in":["   "]}}`,
		`{"id":{"in":["a",123]}}`,
		`{"id":{"in":[["a"]]}}`,
		`{"id":{"contains":"a"}}`,
		`{"id":{"startsWith":"a"}}`,
		`{"id":{"gte":"a"}}`,
		`{"id":{"lte":"a"}}`,
		`{"id":{"unknown":"a"}}`,
		`{"org_id":7}`,
		`{"created_at":"2026-01-01T00:00:00Z"}`,
		`{"updated_at":"2026-01-01T00:00:00Z"}`,
	}

	for _, raw := range invalidFilters {
		w := f.request(t, http.MethodGet, "/api/resources/customers?filter="+url.QueryEscape(raw), "7", "", "")
		if w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("filter %s status=%d want 422 body=%s", raw, w.Code, w.Body.String())
		}
	}
}
