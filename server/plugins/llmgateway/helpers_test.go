package llmgateway

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func memberFixture(t *testing.T, u *upstream, model string) *httpFixture {
	t.Helper()
	f := newHTTPFixture(t, 1, 1, "member")
	id := createProvider(t, f, ProviderInput{Name: "stub", Backend: "openai", APIKey: "k-test",
		BaseURL: "http://placeholder.invalid", Model: model})
	withUpstream(t, f, u, id)
	return f
}

func sentBody(t *testing.T, u *upstream) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(u.last(t).body), &body); err != nil {
		t.Fatalf("the upstream body is not JSON: %v", err)
	}
	return body
}

func postStream(t *testing.T, f *httpFixture, path, body string) (int, http.Header, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, f.server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, string(raw)
}
