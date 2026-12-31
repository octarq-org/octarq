package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/octarq-org/octarq/server/config"
)

func TestDevMountProxyServesRegisteredMounts(t *testing.T) {
	frontend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Dev-Mount-Proxy", "active")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("mount proxied: " + r.URL.Path))
	}))
	defer frontend.Close()

	webFS := fstest.MapFS{
		"index.html": {Data: []byte("admin index")},
	}
	appFS := fstest.MapFS{
		"index.html":     {Data: []byte("app index")},
		"assets/main.js": {Data: []byte("embedded asset")},
	}
	srv, err := New(&config.Config{DevMountProxy: frontend.URL}, hostsDB(t), mockAPI{}, nil, webFS, []StaticMount{{Prefix: "/app", FS: appFS}}, RuntimeSettings{})
	if err != nil {
		t.Fatalf("build server with dev mount proxy: %v", err)
	}

	tests := []struct {
		name       string
		path       string
		wantCode   int
		wantBody   string
		wantHeader bool
	}{
		{name: "mount root", path: "/app/", wantCode: http.StatusOK, wantBody: "mount proxied: /app/", wantHeader: true},
		{name: "mount asset", path: "/app/assets/main.js", wantCode: http.StatusOK, wantBody: "mount proxied: /app/assets/main.js", wantHeader: true},
		{name: "api untouched", path: "/api/test", wantCode: http.StatusOK, wantBody: "api response", wantHeader: false},
		{name: "admin untouched", path: "/admin/", wantCode: http.StatusOK, wantBody: "admin index", wantHeader: false},
		{name: "status untouched", path: "/status", wantCode: http.StatusOK, wantBody: "admin index", wantHeader: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			if rec.Code != tt.wantCode {
				t.Errorf("path %s: code = %d, want %d", tt.path, rec.Code, tt.wantCode)
			}
			if rec.Body.String() != tt.wantBody {
				t.Errorf("path %s: body = %q, want %q", tt.path, rec.Body.String(), tt.wantBody)
			}
			if got := rec.Header().Get("X-Dev-Mount-Proxy") == "active"; got != tt.wantHeader {
				t.Errorf("path %s: proxied header = %v, want %v", tt.path, got, tt.wantHeader)
			}
		})
	}
}

func TestDevMountProxyDisabledServesEmbeddedMount(t *testing.T) {
	webFS := fstest.MapFS{
		"index.html": {Data: []byte("admin index")},
	}
	appFS := fstest.MapFS{
		"index.html":     {Data: []byte("app index")},
		"assets/main.js": {Data: []byte("embedded asset")},
	}
	srv, err := New(&config.Config{}, hostsDB(t), mockAPI{}, nil, webFS, []StaticMount{{Prefix: "/app", FS: appFS}}, RuntimeSettings{})
	if err != nil {
		t.Fatalf("build server without dev mount proxy: %v", err)
	}

	for _, tc := range []struct {
		path string
		want string
	}{
		{path: "/app/", want: "app index"},
		{path: "/app/assets/main.js", want: "embedded asset"},
		{path: "/admin/", want: "admin index"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("path %s: code = %d, want 200", tc.path, rec.Code)
		}
		if rec.Body.String() != tc.want {
			t.Errorf("path %s: body = %q, want %q", tc.path, rec.Body.String(), tc.want)
		}
	}
}

func TestDevMountProxyRejectsInvalidURL(t *testing.T) {
	for _, raw := range []string{"://invalid-url", "localhost:5173", "http://"} {
		srv, err := New(&config.Config{DevMountProxy: raw}, hostsDB(t), mockAPI{}, nil, nil, nil, RuntimeSettings{})
		if err == nil {
			t.Fatalf("DevMountProxy %q unexpectedly built server %v", raw, srv)
		}
		if !strings.Contains(err.Error(), "invalid OCTARQ_DEV_MOUNT_PROXY URL") {
			t.Errorf("DevMountProxy %q: error = %q, want invalid OCTARQ_DEV_MOUNT_PROXY URL", raw, err.Error())
		}
	}
}
