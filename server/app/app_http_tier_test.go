package app

import (
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

type httpTierTestIn struct{}

type httpTierTestOut struct {
	OK bool `json:"ok"`
}

type httpTierTestPlugin struct {
	freeCalls int
	proCalls  int
}

func (p *httpTierTestPlugin) Name() string { return "http-tier-test" }
func (p *httpTierTestPlugin) Describe() plugin.Info {
	return plugin.Info{Title: "HTTP Tier Test", Core: true, EnabledByDefault: true}
}
func (p *httpTierTestPlugin) Models() []any { return nil }

func (p *httpTierTestPlugin) Mount(_ plugin.Mux, ctx *plugin.Context) {
	_ = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[httpTierTestIn, httpTierTestOut]{
		Name:        "http_tier_free",
		Method:      "GET",
		Path:        "/api/http-tier-test/free",
		RequireAuth: true,
		Handler: func(_ context.Context, _ httpTierTestIn) (*httpTierTestOut, error) {
			p.freeCalls++
			return &httpTierTestOut{OK: true}, nil
		},
	})
	_ = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[httpTierTestIn, httpTierTestOut]{
		Name:        "http_tier_pro",
		Method:      "GET",
		Path:        "/api/http-tier-test/pro",
		RequireAuth: true,
		Tier:        "pro",
		Handler: func(_ context.Context, _ httpTierTestIn) (*httpTierTestOut, error) {
			p.proCalls++
			return &httpTierTestOut{OK: true}, nil
		},
	})
}

func seedAuthenticatedSession(t *testing.T, a *App) (uint, *http.Cookie) {
	t.Helper()
	u := models.User{Email: "tier@test.example", EmailVerified: true}
	if err := a.gdb.Create(&u).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	o := models.Org{Name: "Tier Org", Slug: "tier-org", InboundToken: "tok-tier"}
	if err := a.gdb.Create(&o).Error; err != nil {
		t.Fatalf("create org: %v", err)
	}
	if err := a.gdb.Create(&models.OrgMember{OrgID: o.ID, UserID: u.ID, Role: "owner"}).Error; err != nil {
		t.Fatalf("create membership: %v", err)
	}
	raw := "tier-test-session-token"
	if err := a.gdb.Create(&models.Session{
		UserID: u.ID, OrgID: o.ID, Token: models.HashToken(raw),
		IP: "192.0.2.1", UserAgent: "test", LastSeenAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour),
	}).Error; err != nil {
		t.Fatalf("create session: %v", err)
	}
	return o.ID, &http.Cookie{Name: "octarq_session", Value: raw}
}

func bootHTTPTierMux(t *testing.T, gate plugin.HTTPTierGate) (*http.ServeMux, *httpTierTestPlugin, uint, *http.Cookie) {
	t.Helper()
	a := bootApp(t)
	a.auth.WithCache(newMapCache())
	p := &httpTierTestPlugin{}
	a.Use(p)
	if gate != nil {
		a.WithHTTPTierGate(gate)
	}
	b, err := a.bootstrap(context.Background(), bootstrapMode{
		label:        "HTTPTierTest",
		httpMode:     true,
		handleRoot:   func(http.Handler) {},
		handleStatic: func(string, fs.FS) {},
		afterMount: func(b *bootstrap) {
			mountEndpointHTTP(b.apiHandler, b.endpointEngine)
		},
	})
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	orgID, cookie := seedAuthenticatedSession(t, a)
	return b.mux, p, orgID, cookie
}

func doTierReq(mux *http.ServeMux, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHTTPTierGateEnforcement(t *testing.T) {
	t.Run("no gate configured fails closed with 402 on tiered route and allows free route", func(t *testing.T) {
		mux, p, _, cookie := bootHTTPTierMux(t, nil)

		proRec := doTierReq(mux, "/api/http-tier-test/pro", cookie)
		if proRec.Code != http.StatusPaymentRequired {
			t.Fatalf("GET /pro status = %d, want 402; body=%s", proRec.Code, proRec.Body.String())
		}
		if !strings.Contains(proRec.Body.String(), "pro") {
			t.Errorf("402 body %q does not name required tier", proRec.Body.String())
		}
		if p.proCalls != 0 {
			t.Errorf("pro handler called %d times, want 0", p.proCalls)
		}

		freeRec := doTierReq(mux, "/api/http-tier-test/free", cookie)
		if freeRec.Code != http.StatusOK {
			t.Fatalf("GET /free status = %d, want 200; body=%s", freeRec.Code, freeRec.Body.String())
		}
		if p.freeCalls != 1 {
			t.Errorf("free handler called %d times, want 1", p.freeCalls)
		}
	})

	t.Run("gate returning false denies tiered route with 402 and allows free route", func(t *testing.T) {
		var sawOrg uint
		var sawTier string
		mux, p, orgID, cookie := bootHTTPTierMux(t, func(ctx context.Context, requiredTier string) bool {
			sawOrg = plugin.OrgIDFromContext(ctx)
			sawTier = requiredTier
			return false
		})

		proRec := doTierReq(mux, "/api/http-tier-test/pro", cookie)
		if proRec.Code != http.StatusPaymentRequired {
			t.Fatalf("GET /pro status = %d, want 402; body=%s", proRec.Code, proRec.Body.String())
		}
		if !strings.Contains(proRec.Body.String(), "pro") {
			t.Errorf("402 body %q does not name required tier", proRec.Body.String())
		}
		if p.proCalls != 0 {
			t.Errorf("pro handler called %d times, want 0", p.proCalls)
		}
		if sawOrg != orgID {
			t.Errorf("gate saw orgID = %d, want %d", sawOrg, orgID)
		}
		if sawTier != "pro" {
			t.Errorf("gate saw tier = %q, want pro", sawTier)
		}

		freeRec := doTierReq(mux, "/api/http-tier-test/free", cookie)
		if freeRec.Code != http.StatusOK {
			t.Fatalf("GET /free status = %d, want 200; body=%s", freeRec.Code, freeRec.Body.String())
		}
		if p.freeCalls != 1 {
			t.Errorf("free handler called %d times, want 1", p.freeCalls)
		}
	})

	t.Run("gate returning true allows tiered route and receives authenticated org", func(t *testing.T) {
		var sawOrg uint
		var sawTier string
		mux, p, orgID, cookie := bootHTTPTierMux(t, func(ctx context.Context, requiredTier string) bool {
			sawOrg = plugin.OrgIDFromContext(ctx)
			sawTier = requiredTier
			return true
		})

		proRec := doTierReq(mux, "/api/http-tier-test/pro", cookie)
		if proRec.Code != http.StatusOK {
			t.Fatalf("GET /pro status = %d, want 200; body=%s", proRec.Code, proRec.Body.String())
		}
		if p.proCalls != 1 {
			t.Errorf("pro handler called %d times, want 1", p.proCalls)
		}
		if sawOrg != orgID {
			t.Errorf("gate saw orgID = %d, want %d", sawOrg, orgID)
		}
		if sawTier != "pro" {
			t.Errorf("gate saw tier = %q, want pro", sawTier)
		}
	})
}
