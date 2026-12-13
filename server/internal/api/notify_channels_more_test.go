package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/internal/notification"
)

func TestSplitChannelConfig(t *testing.T) {
	meta, secrets, redacted, err := splitChannelConfig(`{"bot_token":"secret123","channel_id":"#general"}`)
	if err != nil {
		t.Fatalf("splitChannelConfig: %v", err)
	}
	if secrets["bot_token"] != "secret123" || meta["channel_id"] != "#general" || len(redacted) != 0 {
		t.Fatalf("unexpected split: meta=%v secrets=%v redacted=%v", meta, secrets, redacted)
	}

	meta, secrets, redacted, err = splitChannelConfig(`{"bot_token":"[REDACTED]","channel_id":"#alerts"}`)
	if err != nil {
		t.Fatalf("splitChannelConfig redacted: %v", err)
	}
	if len(secrets) != 0 || meta["channel_id"] != "#alerts" || len(redacted) != 1 {
		t.Fatalf("unexpected redacted split: meta=%v secrets=%v redacted=%v", meta, secrets, redacted)
	}

	if _, _, _, err := splitChannelConfig("not-json"); err == nil {
		t.Fatal("expected error for malformed JSON")
	}
	if got := marshalChannelConfigMap(nil); got != "{}" {
		t.Errorf("marshalChannelConfigMap(nil) = %q, want {}", got)
	}
}

func TestNotificationChannelsHTTPFlow(t *testing.T) {
	h, srv, db := newTestHandlerRaw(t)
	adminCookies := loginCookies(t, srv)

	memberUser := models.User{Email: "notadmin@example.com"}
	db.Create(&memberUser)
	db.Create(&models.OrgMember{OrgID: 1, UserID: memberUser.ID, Role: "member"})
	memberCookies := sessionCookies(t, memberUser.ID, 1)

	rec := do(srv, "GET", "/api/notification-channel-types", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "GET", "/api/notification-channel-types", adminCookies, "")
	requireStatus(t, rec, http.StatusOK)

	rec = do(srv, "POST", "/api/notification-channels", adminCookies, `{"name":"","type":""}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "POST", "/api/notification-channels", memberCookies, `{"name":"Webhook","type":"webhook"}`)
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "POST", "/api/notification-channels", adminCookies, `{
		"name": "Dev Ops Slack",
		"type": "webhook",
		"config": "{\"webhook_url\":\"https://hooks.slack.com/services/123\",\"token\":\"supersecret\"}",
		"enabled": true
	}`)
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("admin create channel: got %d (%s)", rec.Code, rec.Body.String())
	}
	var created models.NotificationChannel
	must(t, json.Unmarshal(rec.Body.Bytes(), &created))
	if created.Name != "Dev Ops Slack" || created.Type != "webhook" {
		t.Errorf("created channel mismatch: %+v", created)
	}

	rec = do(srv, "GET", "/api/notification-channels", adminCookies, "")
	requireStatus(t, rec, http.StatusOK)
	var channels []models.NotificationChannel
	must(t, json.Unmarshal(rec.Body.Bytes(), &channels))
	if len(channels) != 1 {
		t.Fatalf("got %d channels, want 1", len(channels))
	}
	if !strings.Contains(channels[0].Config, "[REDACTED]") {
		t.Errorf("channel config not redacted in list: %q", channels[0].Config)
	}

	rec = do(srv, "PUT", fmt.Sprintf("/api/notification-channels/%d", created.ID), adminCookies, `{
		"name": "Updated Slack",
		"config": "{\"webhook_url\":\"https://hooks.slack.com/services/456\",\"token\":\"[REDACTED]\"}"
	}`)
	requireStatus(t, rec, http.StatusOK)

	var updated models.NotificationChannel
	db.First(&updated, created.ID)
	if strings.Contains(updated.Config, "supersecret") {
		t.Fatalf("DB config column leaked secret: %q", updated.Config)
	}
	resolved, err := notification.ResolveChannelConfigJSON(context.Background(), h.vault(), updated)
	if err != nil {
		t.Fatalf("ResolveChannelConfigJSON: %v", err)
	}
	if !strings.Contains(resolved, "supersecret") || !strings.Contains(resolved, "services/456") {
		t.Errorf("preserved secret or updated webhook_url missing in Vault: %q", resolved)
	}

	rec = do(srv, "PUT", fmt.Sprintf("/api/notification-channels/%d", created.ID), adminCookies, `{
		"type": "slack",
		"config": "{\"channel\":\"#ops\",\"bot_token\":\"xoxb-rotated\"}"
	}`)
	requireStatus(t, rec, http.StatusOK)
	rec = do(srv, "PUT", fmt.Sprintf("/api/notification-channels/%d", created.ID), adminCookies, `{
		"config": "{\"channel\":\"#ops-plain\"}"
	}`)
	requireStatus(t, rec, http.StatusOK)
	db.First(&updated, created.ID)
	if updated.VaultItemID != 0 {
		t.Fatalf("expected VaultItemID cleared when secret removed, got %d", updated.VaultItemID)
	}
	rec = do(srv, "PUT", fmt.Sprintf("/api/notification-channels/%d", created.ID), adminCookies, `{
		"config": "{\"channel\":\"#ops-resecret\",\"bot_token\":\"xoxb-new\"}"
	}`)
	requireStatus(t, rec, http.StatusOK)
	rec = do(srv, "PUT", fmt.Sprintf("/api/notification-channels/%d", created.ID), adminCookies, `{
		"config": "not-json"
	}`)
	requireStatus(t, rec, http.StatusBadRequest)

	rec = do(srv, "PUT", "/api/notification-channels/999999", adminCookies, `{"name":"test"}`)
	requireStatus(t, rec, http.StatusNotFound)

	rec = do(srv, "DELETE", fmt.Sprintf("/api/notification-channels/%d", created.ID), nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "DELETE", fmt.Sprintf("/api/notification-channels/%d", created.ID), memberCookies, "")
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "DELETE", "/api/notification-channels/999999", adminCookies, "")
	requireStatus(t, rec, http.StatusNotFound)

	rec = do(srv, "DELETE", fmt.Sprintf("/api/notification-channels/%d", created.ID), adminCookies, "")
	requireStatus(t, rec, http.StatusOK)
	var count int64
	db.Model(&models.NotificationChannel{}).Where("id = ?", created.ID).Count(&count)
	if count != 0 {
		t.Errorf("channel still exists after delete")
	}

	rec = do(srv, "POST", "/api/notification-channels/999999/test", nil, "")
	requireStatus(t, rec, http.StatusUnauthorized)

	rec = do(srv, "POST", "/api/notification-channels/999999/test", memberCookies, "")
	requireStatus(t, rec, http.StatusForbidden)

	rec = do(srv, "POST", "/api/notification-channels/999999/test", adminCookies, "")
	requireStatus(t, rec, http.StatusNotFound)

	ctx := context.Background()
	if _, err := h.listNotificationChannelTypes(ctx, &ListNotificationChannelTypesInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in listNotificationChannelTypes")
	}
	if _, err := h.listNotificationChannels(ctx, &ListNotificationChannelsInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in listNotificationChannels")
	}
	if _, err := h.createNotificationChannel(ctx, &CreateNotificationChannelInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in createNotificationChannel")
	}
	if _, err := h.updateNotificationChannel(ctx, &UpdateNotificationChannelInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in updateNotificationChannel")
	}
	if _, err := h.deleteNotificationChannel(ctx, &DeleteNotificationChannelInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in deleteNotificationChannel")
	}
	if _, err := h.testNotificationChannel(ctx, &TestNotificationChannelInput{Ctx: nil}); err == nil {
		t.Error("expected error for nil Ctx in testNotificationChannel")
	}
}
