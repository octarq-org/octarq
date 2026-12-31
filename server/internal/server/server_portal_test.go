package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/octarq-org/octarq/server/config"
)

func TestStaticMountValidation(t *testing.T) {
	webFS := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("admin")}}
	portalFS := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("portal")}}
	cases := []struct {
		name   string
		mounts []StaticMount
		want   string
	}{
		{"no leading slash", []StaticMount{{Prefix: "portal", FS: portalFS}}, "invalid static mount prefix"},
		{"root", []StaticMount{{Prefix: "/", FS: portalFS}}, "invalid static mount prefix"},
		{"trailing slash", []StaticMount{{Prefix: "/portal/", FS: portalFS}}, "invalid static mount prefix"},
		{"unclean", []StaticMount{{Prefix: "/a/../portal", FS: portalFS}}, "invalid static mount prefix"},
		{"query", []StaticMount{{Prefix: "/portal?x=1", FS: portalFS}}, "invalid static mount prefix"},
		{"nil fs", []StaticMount{{Prefix: "/portal", FS: nil}}, "has no filesystem"},
		{"duplicate", []StaticMount{{Prefix: "/portal", FS: portalFS}, {Prefix: "/portal", FS: portalFS}}, "duplicate static mount prefix"},
		{"reserved api", []StaticMount{{Prefix: "/api/links", FS: portalFS}}, "reserved by the host"},
		{"reserved admin", []StaticMount{{Prefix: "/admin", FS: portalFS}}, "reserved by the host"},
		{"reserved status", []StaticMount{{Prefix: "/status", FS: portalFS}}, "reserved by the host"},
		{"missing index", []StaticMount{{Prefix: "/portal", FS: fstest.MapFS{"other.html": &fstest.MapFile{Data: []byte("x")}}}}, "index.html"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := New(&config.Config{}, hostsDB(t), mockAPI{}, nil, webFS, tc.mounts, RuntimeSettings{})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got err %v, want %q", err, tc.want)
			}
		})
	}
}

func TestTenantHostRootUsesRootFallbackAndKeepsAdminSurface(t *testing.T) {
	webFS := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("admin app")}}
	portalFS := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("portal app")}}
	db := hostsDB(t, testOrgHost{OrgID: 7, Host: "portal.example", Traffic: true, Source: "test"})
	fallback := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("public home " + r.URL.Path))
	})
	srv, err := New(&config.Config{}, db, mockAPI{}, fallback, webFS, []StaticMount{{Prefix: "/portal", FS: portalFS}}, RuntimeSettings{})
	if err != nil {
		t.Fatalf("build server: %v", err)
	}
	cases := []struct {
		host, path string
		code       int
		body       string
		location   string
	}{
		{"portal.example", "/", http.StatusOK, "public home /", ""},
		{"portal.example", "/about", http.StatusOK, "public home /about", ""},
		{"portal.example", "/portal", http.StatusOK, "portal app", ""},
		{"portal.example", "/portal/assets/app.js", http.StatusOK, "portal app", ""},
		{"portal.example", "/admin/", http.StatusNotFound, "", ""},
		{"app.example.net", "/", http.StatusFound, "", "/admin/"},
		{"app.example.net", "/admin/", http.StatusOK, "admin app", ""},
	}
	for _, tc := range cases {
		req := httptest.NewRequest("GET", tc.path, nil)
		req.Host = tc.host
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != tc.code {
			t.Fatalf("%s%s code = %d, want %d; body=%q", tc.host, tc.path, rec.Code, tc.code, rec.Body.String())
		}
		if tc.body != "" && !strings.Contains(rec.Body.String(), tc.body) {
			t.Fatalf("%s%s body = %q, want %q", tc.host, tc.path, rec.Body.String(), tc.body)
		}
		if tc.location != "" && rec.Header().Get("Location") != tc.location {
			t.Fatalf("%s%s location = %q, want %q", tc.host, tc.path, rec.Header().Get("Location"), tc.location)
		}
	}
}
