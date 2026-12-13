package plugin_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
)

func TestTestHostAndMocks(t *testing.T) {
	for _, tc := range []struct {
		name     string
		host     *plugin.TestHost
		session  *plugin.TestSession
		crypto   *plugin.TestCrypto
		settings *plugin.TestSettings
		events   *plugin.TestEvents
		payload  string
	}{
		{"nil", nil, nil, nil, nil, nil, "plain"},
		{"empty", &plugin.TestHost{}, &plugin.TestSession{}, &plugin.TestCrypto{}, &plugin.TestSettings{}, &plugin.TestEvents{}, "test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.host.Session() == nil || tc.host.Settings() == nil || tc.host.Events() == nil {
				t.Fatal("expected non-nil noop fallback from TestHost")
			}
			if tc.host.Crypto() != nil || tc.host.TenantDB(1) != nil {
				t.Fatal("expected nil Crypto and TenantDB from TestHost")
			}

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.session.UserID(req) != 0 || tc.session.OrgID(req) != 0 || tc.session.OrgRole(req) != "" {
				t.Fatal("expected zero values from TestSession")
			}
			if !tc.session.RequireRole(req, "admin") || !tc.session.RequirePerm(req, "p", "a") {
				t.Fatal("expected true default from TestSession")
			}
			if tc.session.IsInstanceAdmin(req) || tc.session.RevokeUserOrgSessions(1, 1) != 0 {
				t.Fatal("expected false/0 from TestSession")
			}

			if enc, err := tc.crypto.Encrypt([]byte(tc.payload)); err != nil || enc != tc.payload {
				t.Fatalf("unexpected Encrypt: %s, %v", enc, err)
			}
			if dec, err := tc.crypto.Decrypt(tc.payload); err != nil || string(dec) != tc.payload {
				t.Fatalf("unexpected Decrypt: %s, %v", string(dec), err)
			}
			if enc, err := tc.crypto.EncryptWithAAD([]byte(tc.payload), []byte("aad")); err != nil || enc != tc.payload {
				t.Fatalf("unexpected EncryptWithAAD: %s, %v", enc, err)
			}
			if dec, err := tc.crypto.DecryptWithAAD(tc.payload, []byte("aad")); err != nil || string(dec) != tc.payload {
				t.Fatalf("unexpected DecryptWithAAD: %s, %v", string(dec), err)
			}
			if _, err := tc.crypto.SubjectVault(1, "s"); err == nil {
				t.Fatal("expected TestCrypto to refuse subject vaults")
			}
			if err := tc.crypto.ShredSubjectKey(1, "s"); err == nil {
				t.Fatal("expected TestCrypto to refuse shredding")
			}

			if tc.settings.GetWorkspaceSetting(1, "k") != "" || tc.settings.GetGlobalSetting("k") != "" {
				t.Fatal("expected empty string from TestSettings")
			}
			if err := tc.settings.SetWorkspaceSetting(1, "k", "v"); err != nil {
				t.Fatal("expected nil error from TestSettings")
			}
			if err := tc.settings.SetGlobalSetting("k", "v"); err != nil {
				t.Fatal("expected nil error from TestSettings")
			}

			tc.events.PublishEvent(1, "e", nil)
			tc.events.RegisterWebhookEvent(plugin.WebhookEventDef{})
			tc.events.OnEvent(nil)
		})
	}

	configuredCrypto := &plugin.TestCrypto{
		EncryptWithAADFn: func(p, a []byte) (string, error) { return "aad:" + string(p) + "/" + string(a), nil },
		DecryptWithAADFn: func(s string, a []byte) ([]byte, error) { return []byte(s + "/" + string(a)), nil },
		SubjectVaultFn: func(uint, string) (plugin.CryptoVault, error) {
			return nil, errors.New("no vault")
		},
		ShredSubjectKeyFn: func(uint, string) error { return errors.New("no shred") },
	}
	if got, err := configuredCrypto.EncryptWithAAD([]byte("p"), []byte("a")); err != nil || got != "aad:p/a" {
		t.Fatalf("configured EncryptWithAAD = %q, %v", got, err)
	}
	if got, err := configuredCrypto.DecryptWithAAD("c", []byte("a")); err != nil || string(got) != "c/a" {
		t.Fatalf("configured DecryptWithAAD = %q, %v", got, err)
	}
	if _, err := configuredCrypto.SubjectVault(1, "s"); err == nil || err.Error() != "no vault" {
		t.Fatalf("configured SubjectVault error = %v, want the mock error", err)
	}
	if err := configuredCrypto.ShredSubjectKey(1, "s"); err == nil || err.Error() != "no shred" {
		t.Fatalf("configured ShredSubjectKey error = %v, want the mock error", err)
	}

	calledEvent := false
	calledEmail := false
	calledWebhook := false
	th := &plugin.TestHost{
		SessionMock: &plugin.TestSession{
			UserIDFn:          func(r *http.Request) uint { return 100 },
			OrgIDFn:           func(r *http.Request) uint { return 200 },
			OrgRoleFn:         func(r *http.Request) string { return "owner" },
			RequireRoleFn:     func(r *http.Request, min string) bool { return min == "owner" },
			RequirePermFn:     func(r *http.Request, p, min string) bool { return true },
			IsInstanceAdminFn: func(r *http.Request) bool { return true },
			RevokeSessionsFn:  func(u, o uint) int { return 5 },
		},
		CryptoMock: &plugin.TestCrypto{
			EncryptFn: func(b []byte) (string, error) { return "enc:" + string(b), nil },
			DecryptFn: func(s string) ([]byte, error) { return []byte("dec:" + s), nil },
		},
		SettingsMock: &plugin.TestSettings{
			GetWorkspaceSettingFn: func(o uint, k string) string { return "ws-" + k },
			SetWorkspaceSettingFn: func(o uint, k, v string) error { return errors.New("cannot set") },
			GetGlobalSettingFn:    func(k string) string { return "g-" + k },
			SetGlobalSettingFn:    func(k, v string) error { return errors.New("cannot set global") },
		},
		EventsMock: &plugin.TestEvents{
			PublishEventFn: func(orgID uint, event string, data any) {
				calledEvent = true
			},
			RegisterWebhookEventFn: func(def plugin.WebhookEventDef) {
				calledWebhook = true
			},
			OnEventFn: func(fn func(string, json.RawMessage)) {
				calledEmail = true
			},
		},
		TenantDBMock: func(orgID uint) *plugin.TenantDB {
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if th.Session().UserID(req) != 100 || th.Session().OrgID(req) != 200 || th.Session().OrgRole(req) != "owner" {
		t.Fatal("unexpected values from th.Session()")
	}
	if !th.Session().RequireRole(req, "owner") || th.Session().RequireRole(req, "superadmin") {
		t.Fatal("unexpected RequireRole result")
	}
	if !th.Session().RequirePerm(req, "p", "m") || !th.Session().IsInstanceAdmin(req) || th.Session().RevokeUserOrgSessions(1, 1) != 5 {
		t.Fatal("unexpected RequirePerm / IsInstanceAdmin / RevokeUserOrgSessions result")
	}

	if enc, _ := th.Crypto().Encrypt([]byte("foo")); enc != "enc:foo" {
		t.Fatalf("unexpected encrypt: %s", enc)
	}
	if dec, _ := th.Crypto().Decrypt("foo"); string(dec) != "dec:foo" {
		t.Fatalf("unexpected decrypt: %s", string(dec))
	}

	if th.Settings().GetWorkspaceSetting(1, "bar") != "ws-bar" || th.Settings().GetGlobalSetting("foo") != "g-foo" {
		t.Fatal("unexpected settings get result")
	}
	if th.Settings().SetWorkspaceSetting(1, "bar", "val") == nil || th.Settings().SetGlobalSetting("foo", "val") == nil {
		t.Fatal("expected settings set error")
	}

	th.Events().PublishEvent(1, "test", nil)
	th.Events().RegisterWebhookEvent(plugin.WebhookEventDef{Key: "test"})
	th.Events().OnEvent(func(topic string, payload json.RawMessage) {})
	if !calledEvent || !calledWebhook || !calledEmail {
		t.Fatal("expected event spine callbacks to have run")
	}

	if th.TenantDB(1) != nil {
		t.Fatal("expected nil TenantDB")
	}
}

func TestContextHelpersAndTenantDB(t *testing.T) {
	ctx := context.Background()
	if plugin.UserIDFromContext(ctx) != 0 {
		t.Fatal("expected 0 UserID for background ctx")
	}
	ctx = plugin.WithUserID(ctx, 88)
	if plugin.UserIDFromContext(ctx) != 88 {
		t.Fatalf("expected 88 UserID, got %d", plugin.UserIDFromContext(ctx))
	}

	var nilCtx *plugin.Context
	if nilCtx.TenantDBFor(1) != nil {
		t.Fatal("expected nil TenantDB from nil Context")
	}
	emptyCtx := &plugin.Context{}
	if emptyCtx.TenantDBFor(1) != nil {
		t.Fatal("expected nil TenantDB from empty Context")
	}
	ctxWithTenant := &plugin.Context{
		TenantDB: func(orgID uint) *plugin.TenantDB {
			return nil
		},
	}
	if ctxWithTenant.TenantDBFor(1) != nil {
		t.Fatal("expected nil TenantDB result")
	}

	if _, err := plugin.NewTenantDB(nil, 1); err == nil {
		t.Fatal("expected error from NewTenantDB with nil DB")
	}

	plugin.RegisterTenantView(nil, plugin.TenantView{Name: "v"})
	plugin.RegisterTenantView(&plugin.Context{}, plugin.TenantView{Name: "v"})
	registered := false
	plugin.RegisterTenantView(&plugin.Context{
		RegisterTenantView: func(view plugin.TenantView) {
			registered = true
		},
	}, plugin.TenantView{Name: "v"})
	if !registered {
		t.Fatal("expected RegisterTenantView callback to fire")
	}
}
