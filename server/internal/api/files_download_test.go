package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

func TestFiles_Download_And_TempToken(t *testing.T) {
	h, srv, _ := newTestHandlerRaw(t)
	tokenUser1, org1ID := createTestUserAndOrg(t, h)
	tokenUser2, _ := createTestUserAndOrg(t, h)

	tmpDir := t.TempDir()
	storage, err := plugin.NewLocalStorageService(tmpDir, []byte("test-secret-key"), "")
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	h.SetStorage(storage)

	ctx := context.Background()
	fileContent := []byte("secret-image-or-document-content")
	key, hash, size, _, err := storage.PutObjectByHash(ctx, bytes.NewReader(fileContent), ".png")
	if err != nil {
		t.Fatalf("put object: %v", err)
	}

	testFile := models.File{
		OrgID:       org1ID,
		Name:        "logo.png",
		Size:        size,
		ContentType: "image/png",
		MD5:         hash,
		Path:        key,
	}
	must(t, h.db.Create(&testFile).Error)

	tokenReqJSON := fmt.Sprintf(`{"file_id": %d, "expire_seconds": 600}`, testFile.ID)
	req := httptest.NewRequest("POST", "/api/files/temp-token", strings.NewReader(tokenReqJSON))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "octarq_session", Value: tokenUser1})
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusOK)

	var tempTokenResp TempTokenResponse
	must(t, json.Unmarshal(rec.Body.Bytes(), &tempTokenResp))
	token := tempTokenResp.Token
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	expectedURL := fmt.Sprintf("/api/files/%d/download?token=%s", testFile.ID, token)
	if tempTokenResp.DownloadURL != expectedURL {
		t.Errorf("expected download URL %s, got %s", expectedURL, tempTokenResp.DownloadURL)
	}

	dlURL := fmt.Sprintf("/api/files/%d/download?token=%s", testFile.ID, token)
	req = httptest.NewRequest("GET", dlURL, nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusOK)
	if rec.Header().Get("Content-Type") != "image/png" {
		t.Errorf("expected image/png, got %s", rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "inline") {
		t.Errorf("expected inline disposition, got %s", rec.Header().Get("Content-Disposition"))
	}
	if !bytes.Equal(rec.Body.Bytes(), fileContent) {
		t.Fatal("downloaded content mismatch")
	}

	req = httptest.NewRequest("GET", dlURL+"&disposition=attachment", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusOK)
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Errorf("expected attachment disposition, got %s", rec.Header().Get("Content-Disposition"))
	}

	req = httptest.NewRequest("GET", fmt.Sprintf("/api/files/%d/download?token=%s", testFile.ID, token+"bad"), nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusUnauthorized)

	req = httptest.NewRequest("GET", fmt.Sprintf("/api/files/%d/download?token=%s", testFile.ID+1, token), nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusUnauthorized)

	req = httptest.NewRequest("GET", fmt.Sprintf("/api/files/%d/download", testFile.ID), nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusUnauthorized)

	req = httptest.NewRequest("GET", fmt.Sprintf("/api/files/%d/download", testFile.ID), nil)
	req.AddCookie(&http.Cookie{Name: "octarq_session", Value: tokenUser1})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusOK)

	req = httptest.NewRequest("GET", fmt.Sprintf("/api/files/%d/download", testFile.ID), nil)
	req.AddCookie(&http.Cookie{Name: "octarq_session", Value: tokenUser2})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusForbidden)

	req = httptest.NewRequest("POST", "/api/files/temp-token", strings.NewReader(`{"file_id": 99999}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "octarq_session", Value: tokenUser1})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusNotFound)

	req = httptest.NewRequest("POST", "/api/files/temp-token", strings.NewReader(fmt.Sprintf(`{"file_id": %d}`, testFile.ID)))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "octarq_session", Value: tokenUser2})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusNotFound)

	req = httptest.NewRequest("POST", "/api/files/temp-token", strings.NewReader(`{"file_id": 0}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "octarq_session", Value: tokenUser1})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusBadRequest)

	req = httptest.NewRequest("GET", fmt.Sprintf("/api/files/%d", testFile.ID), nil)
	req.AddCookie(&http.Cookie{Name: "octarq_session", Value: tokenUser1})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusOK)
	var getFile models.File
	must(t, json.Unmarshal(rec.Body.Bytes(), &getFile))
	if getFile.ID != testFile.ID {
		t.Errorf("expected file ID %d, got %d", testFile.ID, getFile.ID)
	}

	req = httptest.NewRequest("GET", fmt.Sprintf("/api/files/%d", testFile.ID), nil)
	req.AddCookie(&http.Cookie{Name: "octarq_session", Value: tokenUser2})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusNotFound)
}

func TestFiles_Download_DeniesUnresolvedOrg(t *testing.T) {
	h, srv, _ := newTestHandlerRaw(t)
	_, org1ID := createTestUserAndOrg(t, h)

	tmpDir := t.TempDir()
	storage, err := plugin.NewLocalStorageService(tmpDir, []byte("test-secret-key"), "")
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	h.SetStorage(storage)

	ctx := context.Background()
	content := []byte("owner-only")
	key, hash, size, _, err := storage.PutObjectByHash(ctx, bytes.NewReader(content), ".txt")
	if err != nil {
		t.Fatalf("put object: %v", err)
	}
	file := models.File{OrgID: org1ID, Name: "doc.txt", Size: size, ContentType: "text/plain", MD5: hash, Path: key}
	must(t, h.db.Create(&file).Error)

	user := models.User{Email: "unresolved@example.com", PasswordHash: "pw"}
	must(t, h.db.Create(&user).Error)
	sessionToken := "unresolved-org-session"
	sess := models.Session{UserID: user.ID, OrgID: 0, Token: models.HashToken(sessionToken), ExpiresAt: time.Now().Add(time.Hour)}
	must(t, h.db.Create(&sess).Error)

	req := httptest.NewRequest("GET", fmt.Sprintf("/api/files/%d/download", file.ID), nil)
	req.AddCookie(&http.Cookie{Name: "octarq_session", Value: sessionToken})
	rec := serve(srv, req)
	requireStatus(t, rec, http.StatusForbidden)
}
