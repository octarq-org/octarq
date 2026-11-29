package plugin

import "testing"

func TestRouteKey(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"query", "/data?create=1", "/data"},
		{"hash", "/settings/security#sessions", "/settings/security"},
		{"query and hash", "/links?tab=domains#top", "/links"},
		{"trailing slash", "/settings/", "/settings"},
		{"repeated trailing slashes", "/links///", "/links"},
		{"missing leading slash", "overview", "/overview"},
		{"repeated leading slashes", "//links", "/links"},
		{"root", "/", "/"},
		{"empty", "", "/"},
		{"whitespace only", "   ", "/"},
		{"outer spaces", "  /overview  ", "/overview"},
		{"query only", "?create=1", "/"},
		{"case preserved", "/Settings/General", "/Settings/General"},
		{"dynamic segment", "/data/:slug", "/data/:slug"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := RouteKey(tc.in); got != tc.want {
				t.Errorf("RouteKey(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
