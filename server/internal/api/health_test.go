package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthEndpoint(t *testing.T) {
	srv, _ := newTestHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := serve(srv, req)

	requireStatus(t, rec, http.StatusOK)

	var resp map[string]any
	must(t, json.Unmarshal(rec.Body.Bytes(), &resp))

	if resp["status"] != "healthy" {
		t.Errorf("expected status 'healthy', got %v", resp["status"])
	}

	for _, key := range []string{"database", "error"} {
		if _, ok := resp[key]; ok {
			t.Errorf("liveness probe exposed %q: %v", key, resp[key])
		}
	}

	timeStr, ok := resp["time"].(string)
	if !ok {
		t.Fatalf("expected time to be a string, got %T", resp["time"])
	}

	if _, err := time.Parse(time.RFC3339, timeStr); err != nil {
		t.Errorf("invalid time format: %v", err)
	}
}
