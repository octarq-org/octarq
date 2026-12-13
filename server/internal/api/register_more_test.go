package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
)

func TestRegisterMore(t *testing.T) {
	h, srv, db := newTestHandlerRaw(t)

	db.Save(&models.Setting{Key: "allow_registration", Value: "false"})
	rec := do(srv, "POST", "/api/auth/register", nil, `{"email":"new@example.com","password":"password123"}`)
	requireStatus(t, rec, http.StatusForbidden)

	db.Save(&models.Setting{Key: "allow_registration", Value: "true"})

	db.Save(&models.Setting{Key: keyRequireEmailVerification, Value: "true"})
	h.registerLimiter.reset("192.0.2.1")
	rec = do(srv, "POST", "/api/auth/register", nil, `{"email":"new@example.com","password":"password123"}`)
	requireStatus(t, rec, http.StatusServiceUnavailable)

	enableMail(t, db)
	h.registerLimiter.reset("192.0.2.1")

	rec = do(srv, "POST", "/api/auth/register", nil, `{"email":"not-an-email","password":"password123"}`)
	requireStatus(t, rec, http.StatusBadRequest)

	h.registerLimiter.reset("192.0.2.1")
	rec = do(srv, "POST", "/api/auth/register", nil, `{"email":"valid@example.com","password":"password123","orgName":"`+strings.Repeat("a", 260)+`"}`)
	requireStatus(t, rec, http.StatusBadRequest)

	h.registerLimiter.reset("192.0.2.1")
	rec = do(srv, "POST", "/api/auth/register", nil, `{"email":"valid@example.com","password":"password123","orgName":"My Custom Team"}`)
	requireStatus(t, rec, http.StatusOK)
	if len(rec.Result().Cookies()) != 0 {
		t.Errorf("register must not issue a session: the next step is in the mailbox")
	}

	h.registerLimiter.reset("192.0.2.1")
	rec = do(srv, "POST", "/api/auth/register", nil, `{"email":"valid@example.com","password":"password123"}`)
	requireStatus(t, rec, http.StatusOK)

	if _, err := h.register(context.Background(), &RegisterInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in register")
	}
}
