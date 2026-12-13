package plugin_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/octarq-org/octarq/server/plugin"
)

func mustNoErr(t *testing.T, err error, what string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

func newHumaAPI() (*http.ServeMux, huma.API) {
	mux := http.NewServeMux()
	return mux, humago.New(mux, huma.DefaultConfig("Test API", "1.0.0"))
}

func serveJSON(t *testing.T, router http.Handler, method, target string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		mustNoErr(t, err, "marshal request body")
		body = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, target, body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func withMCPClient(t *testing.T, sessionCtx context.Context, register func(*mcp.Server) error) *mcp.ClientSession {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0"}, nil)
	mustNoErr(t, register(srv), "RegisterMCP")
	cli := mcp.NewClient(&mcp.Implementation{Name: "client", Version: "1.0"}, nil)
	sT, cT := mcp.NewInMemoryTransports()
	sSes, err := srv.Connect(sessionCtx, sT, nil)
	mustNoErr(t, err, "server connect")
	cSes, err := cli.Connect(sessionCtx, cT, nil)
	mustNoErr(t, err, "client connect")
	t.Cleanup(func() {
		_ = cSes.Close()
		_ = sSes.Close()
	})
	return cSes
}

func mustRejectConfig(t *testing.T, schema plugin.ConfigSchema, input map[string]any, field string) {
	t.Helper()
	err := schema.Validate(input)
	if err == nil {
		t.Fatalf("expected error for %s", field)
	}
	if !strings.Contains(err.Error(), field) {
		t.Fatalf("expected error to mention %q, got: %v", field, err)
	}
}

func assertHostFailsClosed(t *testing.T, h plugin.Host) {
	t.Helper()
	if _, err := h.LookupCredential(context.Background(), 1, plugin.CredentialQuery{ProviderType: "mail"}); !errors.Is(err, plugin.ErrCredentialResolverUnavailable) {
		t.Fatalf("expected ErrCredentialResolverUnavailable, got %v", err)
	}
	raw, err := h.HarnessSpec(context.Background(), 1)
	if err != nil || raw != nil {
		t.Fatalf("expected no published harness, got %q / %v", raw, err)
	}
}
