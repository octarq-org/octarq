package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/internal/eventbus"
)

func TestRealtimeStreamReceivesPluginBrokerEventsWithinTenant(t *testing.T) {
	srv, _ := newRealtimeStreamTestHandler(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/api/realtime/stream?events=job.progress", nil).WithContext(ctx)
	addCookies(req, sessionCookies(t, 1, 400))
	buf := newSafeBuffer()
	rec := &safeTestRecorder{ResponseRecorder: httptest.NewRecorder(), buf: buf}
	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.ServeHTTP(rec, req)
	}()
	must(t, buf.waitForString("event: connected", 3*time.Second))

	if err := eventbus.Realtime().Publish(999, "job.progress", map[string]any{"percent": 1}); err != nil {
		t.Fatalf("Publish for another tenant: %v", err)
	}
	if err := eventbus.Realtime().Publish(400, "job.progress", map[string]any{"percent": 40}); err != nil {
		t.Fatalf("Publish for current tenant: %v", err)
	}
	must(t, buf.waitForString("event: job.progress", 3*time.Second))
	must(t, buf.waitForString(`"percent":40`, 3*time.Second))
	output := buf.String()
	if strings.Contains(output, `"percent":1`) {
		t.Fatalf("tenant boundary violation: %s", output)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not exit after context cancel")
	}
}
