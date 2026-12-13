package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/octarq-org/octarq/server/internal/models"
)

func TestNotificationPreferencesAPI(t *testing.T) {
	_, srv, db := newTestHandlerWithInstance(t)

	user1Cookies := sessionCookies(t, 1, 1)
	user2Cookies := sessionCookies(t, 2, 1)

	recGetUnauth := do(srv, http.MethodGet, "/api/notification-preferences", nil, "")
	requireStatus(t, recGetUnauth, http.StatusUnauthorized)

	recGetEmpty := do(srv, http.MethodGet, "/api/notification-preferences", user1Cookies, "")
	requireStatus(t, recGetEmpty, http.StatusOK)
	var emptyList []models.NotificationPreference
	json.Unmarshal(recGetEmpty.Body.Bytes(), &emptyList)
	if len(emptyList) != 0 {
		t.Fatalf("expected empty preferences, got %d", len(emptyList))
	}

	recPutUnauth := do(srv, http.MethodPut, "/api/notification-preferences", nil, `{"preferences":[]}`)
	requireStatus(t, recPutUnauth, http.StatusUnauthorized)

	putBody := `{
		"preferences": [
			{"eventPattern": "security.*", "channels": ["email", "in_app"]},
			{"eventPattern": "cron.*", "channels": ["in_app"]}
		]
	}`
	recPut := do(srv, http.MethodPut, "/api/notification-preferences", user1Cookies, putBody)
	if recPut.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recPut.Code, recPut.Body.String())
	}
	var putResp []models.NotificationPreference
	must(t, json.Unmarshal(recPut.Body.Bytes(), &putResp))
	if len(putResp) != 2 {
		t.Fatalf("expected 2 preferences, got %d", len(putResp))
	}

	recGet := do(srv, http.MethodGet, "/api/notification-preferences", user1Cookies, "")
	if recGet.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recGet.Code)
	}
	var getResp []models.NotificationPreference
	json.Unmarshal(recGet.Body.Bytes(), &getResp)
	if len(getResp) != 2 {
		t.Fatalf("expected 2 preferences, got %d", len(getResp))
	}

	recUser2 := do(srv, http.MethodGet, "/api/notification-preferences", user2Cookies, "")
	requireStatus(t, recUser2, http.StatusOK)
	var user2Resp []models.NotificationPreference
	json.Unmarshal(recUser2.Body.Bytes(), &user2Resp)
	if len(user2Resp) != 0 {
		t.Fatalf("expected user 2 to have 0 preferences, got %d", len(user2Resp))
	}

	putSingle := `{
		"eventPattern": "backup.*",
		"channels": ["email"]
	}`
	recSingle := do(srv, http.MethodPut, "/api/notification-preferences", user1Cookies, putSingle)
	requireStatus(t, recSingle, http.StatusOK)
	var singleResp []models.NotificationPreference
	json.Unmarshal(recSingle.Body.Bytes(), &singleResp)
	foundBackup := false
	for _, p := range singleResp {
		if p.EventPattern == "backup.*" {
			foundBackup = true
		}
	}
	if !foundBackup {
		t.Errorf("expected backup.* preference to be added")
	}

	_ = db
}
