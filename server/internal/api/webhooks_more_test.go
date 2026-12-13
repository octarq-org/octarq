package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
)

func TestWebhooksEventsAndCRUD(t *testing.T) {
	srv, db := newTestHandler(t)
	adminCookies := loginCookies(t, srv)

	memberUser := models.User{Email: "memberwh@example.com"}
	db.Create(&memberUser)
	db.Create(&models.OrgMember{OrgID: 1, UserID: memberUser.ID, Role: "member"})
	memberCookies := sessionCookies(t, memberUser.ID, 1)

	rec := do(srv, "GET", "/api/webhooks/events", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/webhooks/events", adminCookies, "")
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "GET", "/api/webhooks", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/webhooks", memberCookies, "")
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "POST", "/api/webhooks", adminCookies, `{"name":"test","url":""}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "POST", "/api/webhooks", memberCookies, `{"name":"test","url":"https://example.com/wh"}`)
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "POST", "/api/webhooks", adminCookies, `{
		"name": "Audit Webhook",
		"url": "https://example.com/audit-webhook",
		"events": "member.role, member.remove"
	}`)
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("admin create webhook: got %d (%s)", rec.Code, rec.Body.String())
	}
	var created struct {
		models.Webhook
		Secret    string `json:"secret"`
		SecretSet bool   `json:"secretSet"`
	}
	must(t, json.Unmarshal(rec.Body.Bytes(), &created))
	if created.Secret == "" || created.Name != "Audit Webhook" || !created.SecretSet {
		t.Errorf("created webhook mismatch: %+v", created)
	}

	rec = do(srv, "GET", "/api/webhooks", adminCookies, "")
	requireStatus(t, rec, http.StatusOK)
	var rawList []map[string]any
	must(t, json.Unmarshal(rec.Body.Bytes(), &rawList))
	if len(rawList) != 1 {
		t.Fatalf("expected 1 webhook, got %d", len(rawList))
	}
	if sec, ok := rawList[0]["secret"]; ok && sec != nil && sec != "" {
		t.Errorf("list webhooks must NOT return plaintext secret, got %v", sec)
	}
	if set, ok := rawList[0]["secretSet"].(bool); !ok || !set {
		t.Errorf("list webhooks secretSet expected true, got %v", rawList[0]["secretSet"])
	}

	rec = do(srv, "PUT", fmt.Sprintf("/api/webhooks/%d", created.ID), nil, `{"name":"test","url":"https://example.com"}`)
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "PUT", fmt.Sprintf("/api/webhooks/%d", created.ID), adminCookies, `{"name":"","url":""}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "PUT", "/api/webhooks/999999", adminCookies, `{"name":"test","url":"https://example.com"}`)
	requireStatus(t, rec, http.StatusNotFound)

	rec = do(srv, "PUT", fmt.Sprintf("/api/webhooks/%d", created.ID), adminCookies, `{
		"name": "Renamed Webhook",
		"url": "https://example.com/wh2",
		"secret": "new-custom-secret-hex",
		"events": "*"
	}`)
	requireStatus(t, rec, http.StatusOK)
	var updateRaw map[string]any
	must(t, json.Unmarshal(rec.Body.Bytes(), &updateRaw))
	if sec, ok := updateRaw["secret"]; ok && sec != nil && sec != "" {
		t.Errorf("update webhook must NOT return secret, got %v", sec)
	}
	if set, ok := updateRaw["secretSet"].(bool); !ok || !set {
		t.Errorf("update webhook secretSet expected true, got %v", updateRaw["secretSet"])
	}

	rec = do(srv, "GET", "/api/webhooks", adminCookies, "")
	rawList = nil
	_ = json.Unmarshal(rec.Body.Bytes(), &rawList)
	if len(rawList) != 1 || rawList[0]["name"] != "Renamed Webhook" {
		t.Errorf("updated webhook mismatch: %+v", rawList)
	}
	if sec, ok := rawList[0]["secret"]; ok && sec != nil && sec != "" {
		t.Errorf("list webhooks after update must NOT return secret, got %v", sec)
	}

	rec = do(srv, "DELETE", fmt.Sprintf("/api/webhooks/%d", created.ID), nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "DELETE", fmt.Sprintf("/api/webhooks/%d", created.ID), memberCookies, "")
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "DELETE", "/api/webhooks/999999", adminCookies, "")
	requireStatus(t, rec, http.StatusNotFound)

	rec = do(srv, "DELETE", fmt.Sprintf("/api/webhooks/%d", created.ID), adminCookies, "")
	requireStatus(t, rec, http.StatusOK)
	var count int64
	db.Model(&models.Webhook{}).Where("id = ?", created.ID).Count(&count)
	if count != 0 {
		t.Errorf("webhook still exists after delete")
	}

	h, srv2, _ := newTestHandlerRaw(t)
	adminCookies2 := loginCookies(t, srv2)
	rec = do(srv2, "POST", "/api/webhooks", adminCookies2, `{"name":"Vault Hook","url":"https://example.com/vh","secret":"test-secret"}`)
	requireStatus(t, rec, http.StatusCreated)
	var vh WebhookCreateView
	_ = json.Unmarshal(rec.Body.Bytes(), &vh)
	var dbHook models.Webhook
	if err := h.db.First(&dbHook, vh.ID).Error; err != nil || dbHook.VaultItemID == 0 {
		t.Fatalf("expected VaultItemID > 0 on saved webhook, got %+v err=%v", dbHook, err)
	}
	sec, err := h.vault().GetSecret(context.Background(), 1, dbHook.VaultItemID)
	if err != nil || sec.Payload["signingSecret"] != "test-secret" {
		t.Errorf("vault GetSecret = (%+v, %v), want signingSecret=test-secret", sec, err)
	}
	_ = h.vault().DeleteSecret(context.Background(), 1, dbHook.VaultItemID)
	rec = do(srv2, "PUT", fmt.Sprintf("/api/webhooks/%d", vh.ID), adminCookies2, `{"name":"Vault Hook","url":"https://example.com/vh","secret":"recreated-sec"}`)
	requireStatus(t, rec, http.StatusOK)
	h.db.Model(&models.Webhook{}).Where("id = ?", vh.ID).Update("vault_item_id", 0)
	rec = do(srv2, "PUT", fmt.Sprintf("/api/webhooks/%d", vh.ID), adminCookies2, `{"name":"Vault Hook","url":"https://example.com/vh","secret":"fresh-sec","enabled":false}`)
	requireStatus(t, rec, http.StatusOK)

	ctx := context.Background()
	if _, err := h.listWebhookEvents(ctx, &ListWebhookEventsInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in listWebhookEvents")
	}
	if _, err := h.listWebhooks(ctx, &ListWebhooksInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in listWebhooks")
	}
	if _, err := h.createWebhook(ctx, &CreateWebhookInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in createWebhook")
	}
	if _, err := h.updateWebhook(ctx, &UpdateWebhookInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in updateWebhook")
	}
	if _, err := h.deleteWebhook(ctx, &DeleteWebhookInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in deleteWebhook")
	}
}
