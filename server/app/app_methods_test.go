package app

import (
	"net/http/httptest"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
)

func TestAppMethods(t *testing.T) {
	a := bootApp(t)

	if a.DB() == nil {
		t.Error("DB() is nil")
	}
	p1 := testDummyPlugin{name: "p1"}
	a.Use(p1)
	if len(a.Plugins()) != 1 {
		t.Errorf("Plugins() length = %d, want 1", len(a.Plugins()))
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/auth/login", nil)
	_, _ = a.loginByEmail(w, r, "admin@example.com")

	if err := a.sendMail(1, "to@example.com", "sub", "<p>hi</p>", "hi"); err == nil {
		t.Error("expected error from sendMail when no mail plugin mounted")
	}

	a.services = plugin.NewRegistry()
	a.services.Provide(plugin.ServiceMessagingSend, plugin.MessagingSender(func(orgID uint, to, subject, html, text string) error {
		return nil
	}))
	if err := a.sendMail(1, "to@example.com", "sub", "<p>hi</p>", "hi"); err != nil {
		t.Errorf("sendMail error: %v", err)
	}
}
