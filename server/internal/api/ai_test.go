package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/auth"
	"github.com/octarq-org/octarq/server/internal/crypto"
	"github.com/octarq-org/octarq/server/internal/geo"
	"github.com/octarq-org/octarq/server/llmprovider"
	"github.com/octarq-org/octarq/server/plugin"
)

func newAITestHandler(t *testing.T) http.Handler {
	t.Helper()
	db := newTestDB(t)
	cfg := &config.Config{AdminUser: "admin", AdminPassword: "pw", SecretKey: "secret"}
	cipher := crypto.New(cfg.SecretKey)
	must(t, cipher.EnableEnvelope(apiEnvStore{db}))
	authMgr := auth.New(cfg, cipher).WithDB(db)
	g, _ := geo.Open("")
	h := New(cfg, db, cipher, authMgr, g, testQueue())
	return h.Routes()
}

func TestAIStatusUnconfigured(t *testing.T) {
	srv := newAITestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/ai/assist/status", nil)
	addCookies(req, sessionCookies(t, 1, 1))
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusOK)
	var st struct {
		Configured bool   `json:"configured"`
		Provider   string `json:"provider"`
	}
	must(t, json.Unmarshal(rec.Body.Bytes(), &st))
	if st.Configured {
		t.Skip("OCTARQ_LLM_*/ANTHROPIC_API_KEY set in this environment")
	}
}

func itoa(v uint) string {
	b, _ := json.Marshal(v)
	return string(b)
}

type namedLLM struct{ name string }

func (n namedLLM) Name() string         { return n.name }
func (n namedLLM) DefaultModel() string { return "m" }
func (n namedLLM) CheapModel() string   { return "m" }
func (n namedLLM) Complete(_ context.Context, _ llmprovider.Request) (llmprovider.Response, error) {
	return llmprovider.Response{}, nil
}

type llmGatewayFunc func(orgID uint) (llmprovider.Provider, error)

func (f llmGatewayFunc) Provider(_ context.Context, orgID uint) (llmprovider.Provider, error) {
	return f(orgID)
}

func TestAIStatusConfigured(t *testing.T) {
	h := &Handler{}
	reg := plugin.NewRegistry()
	reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) {
		return namedLLM{name: "provider-org-1"}, nil
	}))
	h.SetServiceLookup(reg.Lookup)
	out, err := h.aiStatus(context.Background(), &AIStatusInput{Ctx: nil})
	if err != nil {
		t.Fatalf("aiStatus: %v", err)
	}
	if !out.Body.Configured || out.Body.Provider != "provider-org-1" {
		t.Fatalf("aiStatus = %+v, want configured provider-org-1", out.Body)
	}
}

func TestAIStatusRejectsNilProvider(t *testing.T) {
	h := &Handler{}
	reg := plugin.NewRegistry()
	reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(_ uint) (llmprovider.Provider, error) {
		return nil, nil
	}))
	h.SetServiceLookup(reg.Lookup)
	out, err := h.aiStatus(context.Background(), &AIStatusInput{Ctx: nil})
	if err != nil {
		t.Fatalf("aiStatus: %v", err)
	}
	if out.Body.Configured || out.Body.Provider != "" {
		t.Fatalf("aiStatus = %+v, want not configured", out.Body)
	}
}

func TestLLMForPerTenant(t *testing.T) {
	h := &Handler{}
	reg := plugin.NewRegistry()
	reg.Provide(plugin.ServiceLLMProvider, llmGatewayFunc(func(orgID uint) (llmprovider.Provider, error) {
		if orgID == 7 {
			return namedLLM{name: "provider-org-7"}, nil
		}
		if orgID == 42 {
			return namedLLM{name: "provider-org-42"}, nil
		}
		return nil, errLLMNotConfigured
	}))
	h.SetServiceLookup(reg.Lookup)

	p7, err7 := h.llmFor(7)
	if err7 != nil || p7 == nil || p7.Name() != "provider-org-7" {
		t.Fatalf("llmFor(7) got p=%v err=%v, want provider-org-7", p7, err7)
	}

	p42, err42 := h.llmFor(42)
	if err42 != nil || p42 == nil || p42.Name() != "provider-org-42" {
		t.Fatalf("llmFor(42) got p=%v err=%v, want provider-org-42", p42, err42)
	}

	if p7.Name() == p42.Name() {
		t.Fatalf("llmFor(7) and llmFor(42) returned the same backend: %s", p7.Name())
	}
}
