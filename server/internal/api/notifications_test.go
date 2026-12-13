package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/internal/notification"
)

func TestNotificationsAPI(t *testing.T) {
	_, srv, db := newTestHandlerWithInstance(t)

	router := notification.NewRouter(db)
	notification.SetDefaultRouter(router)

	user1Cookies := sessionCookies(t, 1, 1)
	user2Cookies := sessionCookies(t, 2, 1)

	recUnauth := do(srv, http.MethodGet, "/api/notifications", nil, "")
	requireStatus(t, recUnauth, http.StatusUnauthorized)

	t1 := time.Now().Add(-2 * time.Hour)
	t2 := time.Now().Add(-1 * time.Hour)
	t3 := time.Now()

	n1 := models.Notification{
		UserID:    "1",
		OrgID:     "1",
		EventType: "security.login_failed",
		Title:     "Login Failed 1",
		Body:      "Details 1",
		CreatedAt: t1,
	}
	n2 := models.Notification{
		UserID:    "1",
		OrgID:     "1",
		EventType: "security.password_changed",
		Title:     "Password Changed",
		Body:      "Details 2",
		ReadAt:    &t2,
		CreatedAt: t2,
	}
	n3 := models.Notification{
		UserID:    "1",
		OrgID:     "1",
		EventType: "cron.job_failed",
		Title:     "Job Failed",
		Body:      "Details 3",
		CreatedAt: t3,
	}
	nOther := models.Notification{
		UserID:    "2",
		OrgID:     "1",
		EventType: "security.login_failed",
		Title:     "User2 Notification",
		Body:      "Details Other",
		CreatedAt: t3,
	}

	must(t, db.Create(&n1).Error)
	must(t, db.Create(&n2).Error)
	must(t, db.Create(&n3).Error)
	must(t, db.Create(&nOther).Error)

	recList := do(srv, http.MethodGet, "/api/notifications", user1Cookies, "")
	if recList.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recList.Code, recList.Body.String())
	}
	var listResp []models.Notification
	must(t, json.Unmarshal(recList.Body.Bytes(), &listResp))
	if len(listResp) != 3 {
		t.Fatalf("expected 3 notifications for user 1, got %d", len(listResp))
	}
	if listResp[0].ID != n3.ID || listResp[1].ID != n2.ID || listResp[2].ID != n1.ID {
		t.Errorf("unexpected order: ids = [%d, %d, %d]", listResp[0].ID, listResp[1].ID, listResp[2].ID)
	}

	recUnread := do(srv, http.MethodGet, "/api/notifications?unread_only=true", user1Cookies, "")
	requireStatus(t, recUnread, http.StatusOK)
	var unreadResp []models.Notification
	must(t, json.Unmarshal(recUnread.Body.Bytes(), &unreadResp))
	if len(unreadResp) != 2 {
		t.Fatalf("expected 2 unread notifications, got %d", len(unreadResp))
	}
	for _, n := range unreadResp {
		if n.ReadAt != nil {
			t.Errorf("expected nil ReadAt for unread notification %d", n.ID)
		}
	}

	recPage := do(srv, http.MethodGet, "/api/notifications?limit=1&offset=1", user1Cookies, "")
	requireStatus(t, recPage, http.StatusOK)
	var pageResp []models.Notification
	must(t, json.Unmarshal(recPage.Body.Bytes(), &pageResp))
	if len(pageResp) != 1 || pageResp[0].ID != n2.ID {
		t.Errorf("expected pageResp to contain n2, got %+v", pageResp)
	}

	recMarkUnauth := do(srv, http.MethodPatch, "/api/notifications/1/read", nil, "")
	requireStatus(t, recMarkUnauth, http.StatusUnauthorized)

	recMark := do(srv, http.MethodPatch, "/api/notifications/1/read", user1Cookies, "")
	requireStatus(t, recMark, http.StatusOK)
	var checkN1 models.Notification
	must(t, db.First(&checkN1, n1.ID).Error)
	if checkN1.ReadAt == nil {
		t.Errorf("expected n1.ReadAt to be set")
	}

	recMarkAgain := do(srv, http.MethodPatch, "/api/notifications/1/read", user1Cookies, "")
	requireStatus(t, recMarkAgain, http.StatusOK)

	recMarkOther := do(srv, http.MethodPatch, "/api/notifications/4/read", user1Cookies, "")
	requireStatus(t, recMarkOther, http.StatusNotFound)

	recMarkMissing := do(srv, http.MethodPatch, "/api/notifications/999999/read", user1Cookies, "")
	requireStatus(t, recMarkMissing, http.StatusNotFound)

	recDelUnauth := do(srv, http.MethodDelete, "/api/notifications/1", nil, "")
	requireStatus(t, recDelUnauth, http.StatusUnauthorized)

	recDelOther := do(srv, http.MethodDelete, "/api/notifications/4", user1Cookies, "")
	requireStatus(t, recDelOther, http.StatusNotFound)

	recDelMissing := do(srv, http.MethodDelete, "/api/notifications/999999", user1Cookies, "")
	requireStatus(t, recDelMissing, http.StatusNotFound)

	recDel := do(srv, http.MethodDelete, "/api/notifications/1", user1Cookies, "")
	requireStatus(t, recDel, http.StatusOK)
	var count int64
	db.Model(&models.Notification{}).Where("id = ?", n1.ID).Count(&count)
	if count != 0 {
		t.Errorf("expected n1 to be deleted from DB, but count = %d", count)
	}

	recListUser2 := do(srv, http.MethodGet, "/api/notifications", user2Cookies, "")
	requireStatus(t, recListUser2, http.StatusOK)
	var user2List []models.Notification
	json.Unmarshal(recListUser2.Body.Bytes(), &user2List)
	if len(user2List) != 1 || user2List[0].ID != nOther.ID {
		t.Errorf("user 2 notifications mismatch: %+v", user2List)
	}
}

func TestRegisteredChannelsAPI(t *testing.T) {
	_, srv, db := newTestHandlerWithInstance(t)

	router := notification.NewRouter(db)
	notification.SetDefaultRouter(router)

	userCookies := sessionCookies(t, 1, 1)

	recUnauth := do(srv, http.MethodGet, "/api/notification-preferences/channels", nil, "")
	requireStatus(t, recUnauth, http.StatusUnauthorized)

	rec := do(srv, http.MethodGet, "/api/notification-preferences/channels", userCookies, "")
	requireStatus(t, rec, http.StatusOK)
	var channels []RegisteredChannelInfo
	must(t, json.Unmarshal(rec.Body.Bytes(), &channels))
	if len(channels) < 2 {
		t.Fatalf("expected at least 2 channels (in_app and email), got %d", len(channels))
	}
	hasInApp, hasEmail := false, false
	for _, ch := range channels {
		if ch.Name == "in_app" {
			hasInApp = true
		}
		if ch.Name == "email" {
			hasEmail = true
			if len(ch.ConfigSchema) == 0 {
				t.Errorf("expected email channel to have ConfigSchema")
			}
		}
	}
	if !hasInApp || !hasEmail {
		t.Errorf("expected in_app and email channels, got %+v", channels)
	}

	recReg := do(srv, http.MethodGet, "/api/notification-channels?registered=true", userCookies, "")
	requireStatus(t, recReg, http.StatusOK)
	var regChannels []RegisteredChannelInfo
	must(t, json.Unmarshal(recReg.Body.Bytes(), &regChannels))
	if len(regChannels) < 2 {
		t.Fatalf("expected at least 2 registered channels, got %d", len(regChannels))
	}
}

func TestNotificationsDirectHandlerErrors(t *testing.T) {
	h, _, _ := newTestHandlerWithInstance(t)
	ctx := context.Background()

	if _, err := h.listNotifications(ctx, &ListNotificationsInput{}); err == nil {
		t.Errorf("expected error for missing context")
	}

	if _, err := h.markNotificationRead(ctx, &MarkNotificationReadInput{}); err == nil {
		t.Errorf("expected error for missing context")
	}

	if _, err := h.deleteNotification(ctx, &DeleteNotificationInput{}); err == nil {
		t.Errorf("expected error for missing context")
	}

	if _, err := h.getNotificationPreferences(ctx, &GetNotificationPreferencesInput{}); err == nil {
		t.Errorf("expected error for missing context")
	}

	if _, err := h.updateNotificationPreferences(ctx, &UpdateNotificationPreferencesInput{}); err == nil {
		t.Errorf("expected error for missing context")
	}

	if _, err := h.listRegisteredChannels(ctx, &ListRegisteredChannelsInput{}); err == nil {
		t.Errorf("expected error for missing context")
	}

	if _, err := h.markAllNotificationsRead(ctx, &MarkAllNotificationsReadInput{}); err == nil {
		t.Errorf("expected error for missing context")
	}

	if _, err := h.resetNotificationPreferences(ctx, &ResetNotificationPreferencesInput{}); err == nil {
		t.Errorf("expected error for missing context")
	}
}

func TestNotificationsReadAllAndRoutesReset(t *testing.T) {
	_, srv, db := newTestHandlerWithInstance(t)
	user1Cookies := sessionCookies(t, 1, 1)

	db.Create(&models.Notification{
		UserID:    "1",
		OrgID:     "1",
		EventType: "system.upgrade",
		Title:     "System Update",
		Body:      "New version available",
		CreatedAt: time.Now(),
	})
	db.Create(&models.Notification{
		UserID:    "1",
		OrgID:     "1",
		EventType: "security.alert",
		Title:     "Security Warning",
		Body:      "Suspicious activity",
		CreatedAt: time.Now(),
	})

	recReadAll := do(srv, http.MethodPost, "/api/notifications/read-all", user1Cookies, "")
	requireStatus(t, recReadAll, http.StatusOK)
	var unreadCount int64
	db.Model(&models.Notification{}).Where("user_id = ? AND read_at IS NULL", "1").Count(&unreadCount)
	if unreadCount != 0 {
		t.Errorf("expected 0 unread notifications after read-all, got %d", unreadCount)
	}

	routesPutBody := `{
		"preferences": [
			{"eventPattern": "system.*", "channels": ["in_app"]},
			{"eventPattern": "security.*", "channels": ["email"]}
		]
	}`
	recPutRoutes := do(srv, http.MethodPut, "/api/notifications/routes", user1Cookies, routesPutBody)
	requireStatus(t, recPutRoutes, http.StatusOK)

	recGetRoutes := do(srv, http.MethodGet, "/api/notifications/routes", user1Cookies, "")
	requireStatus(t, recGetRoutes, http.StatusOK)
	var routes []models.NotificationPreference
	json.Unmarshal(recGetRoutes.Body.Bytes(), &routes)
	if len(routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(routes))
	}

	recReset := do(srv, http.MethodPost, "/api/notifications/routes/reset", user1Cookies, "")
	if recReset.Code != http.StatusOK {
		t.Fatalf("expected 200 on reset routes, got %d", recReset.Code)
	}

	recGetAfterReset := do(srv, http.MethodGet, "/api/notifications/routes", user1Cookies, "")
	var routesAfter []models.NotificationPreference
	json.Unmarshal(recGetAfterReset.Body.Bytes(), &routesAfter)
	if len(routesAfter) != 0 {
		t.Errorf("expected 0 routes after reset, got %d", len(routesAfter))
	}
}
