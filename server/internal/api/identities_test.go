package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func TestListIdentities(t *testing.T) {
	srv, db := newTestHandler(t)
	cookies := loginCookies(t, srv)

	var user models.User
	must(t, db.Where("email = ?", "admin").First(&user).Error)

	rec := do(srv, "GET", "/api/account/identities", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/account/identities", cookies, "")
	requireStatus(t, rec, http.StatusOK)
	var emptyList []IdentityRow
	must(t, json.Unmarshal(rec.Body.Bytes(), &emptyList))
	if len(emptyList) != 0 {
		t.Fatalf("got %d identities, want 0", len(emptyList))
	}

	id1 := models.UserIdentity{
		UserID:    user.ID,
		Provider:  "github",
		Issuer:    "https://github.com",
		Subject:   "gh-12345",
		Email:     "admin@github.com",
		CreatedAt: time.Now(),
	}
	id2 := models.UserIdentity{
		UserID:    user.ID,
		Provider:  "google",
		Issuer:    "https://accounts.google.com",
		Subject:   "google-67890",
		Email:     "admin@gmail.com",
		CreatedAt: time.Now(),
	}
	otherUser := models.User{
		Email: "other@example.com",
	}
	must(t, db.Create(&otherUser).Error)
	idOther := models.UserIdentity{
		UserID:    otherUser.ID,
		Provider:  "github",
		Issuer:    "https://github.com",
		Subject:   "gh-99999",
		Email:     "other@github.com",
		CreatedAt: time.Now(),
	}
	must(t, db.Create(&id1).Error)
	must(t, db.Create(&id2).Error)
	must(t, db.Create(&idOther).Error)

	rec = do(srv, "GET", "/api/account/identities", cookies, "")
	requireStatus(t, rec, http.StatusOK)
	var list []IdentityRow
	must(t, json.Unmarshal(rec.Body.Bytes(), &list))
	if len(list) != 2 {
		t.Fatalf("got %d identities, want 2", len(list))
	}
	if list[0].Provider != "github" || list[0].Email != "admin@github.com" {
		t.Errorf("list[0] mismatch: %+v", list[0])
	}
	if list[1].Provider != "google" || list[1].Email != "admin@gmail.com" {
		t.Errorf("list[1] mismatch: %+v", list[1])
	}
}

func TestUnlinkIdentity(t *testing.T) {
	srv, db := newTestHandler(t)
	cookies := loginCookies(t, srv)

	var user models.User
	must(t, db.Where("email = ?", "admin").First(&user).Error)

	id1 := models.UserIdentity{
		UserID:   user.ID,
		Provider: "github",
		Issuer:   "https://github.com",
		Subject:  "gh-12345",
		Email:    "admin@github.com",
	}
	must(t, db.Create(&id1).Error)

	rec := do(srv, "DELETE", fmt.Sprintf("/api/account/identities/%d", id1.ID), nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "DELETE", "/api/account/identities/999999", cookies, "")
	requireStatus(t, rec, http.StatusNotFound)

	otherUser := models.User{
		Email: "other2@example.com",
	}
	must(t, db.Create(&otherUser).Error)
	idOther := models.UserIdentity{
		UserID:   otherUser.ID,
		Provider: "github",
		Issuer:   "https://github.com",
		Subject:  "gh-88888",
		Email:    "other2@github.com",
	}
	must(t, db.Create(&idOther).Error)
	rec = do(srv, "DELETE", fmt.Sprintf("/api/account/identities/%d", idOther.ID), cookies, "")
	requireStatus(t, rec, http.StatusNotFound)

	ssoUser := models.User{
		Email:        "sso@example.com",
		PasswordHash: "",
	}
	must(t, db.Create(&ssoUser).Error)
	ssoId1 := models.UserIdentity{
		UserID:   ssoUser.ID,
		Provider: "google",
		Issuer:   "https://accounts.google.com",
		Subject:  "google-sso-1",
		Email:    "sso@example.com",
	}
	must(t, db.Create(&ssoId1).Error)

	ssoCookies := sessionCookies(t, ssoUser.ID, 1)
	rec = do(srv, "DELETE", fmt.Sprintf("/api/account/identities/%d", ssoId1.ID), ssoCookies, "")
	requireStatus(t, rec, http.StatusConflict)

	ssoId2 := models.UserIdentity{
		UserID:   ssoUser.ID,
		Provider: "github",
		Issuer:   "https://github.com",
		Subject:  "github-sso-2",
		Email:    "sso@example.com",
	}
	must(t, db.Create(&ssoId2).Error)
	rec = do(srv, "DELETE", fmt.Sprintf("/api/account/identities/%d", ssoId2.ID), ssoCookies, "")
	requireStatus(t, rec, http.StatusOK)
	var count int64
	db.Model(&models.UserIdentity{}).Where("id = ?", ssoId2.ID).Count(&count)
	if count != 0 {
		t.Fatalf("ssoId2 still exists in db after unlink")
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("somepass"), bcrypt.MinCost)
	db.Model(&user).Update("password_hash", string(hash))
	rec = do(srv, "DELETE", fmt.Sprintf("/api/account/identities/%d", id1.ID), cookies, "")
	requireStatus(t, rec, http.StatusOK)
	db.Model(&models.UserIdentity{}).Where("id = ?", id1.ID).Count(&count)
	if count != 0 {
		t.Fatalf("id1 still exists in db after unlink")
	}

	h, _, _ := newTestHandlerRaw(t)
	if _, err := h.listIdentities(context.Background(), &ListIdentitiesInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in listIdentities")
	}
	if _, err := h.unlinkIdentity(context.Background(), &UnlinkIdentityInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in unlinkIdentity")
	}
}
