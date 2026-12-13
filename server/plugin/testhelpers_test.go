package plugin

import (
	"encoding/json"
	"errors"
	"testing"
)

func mustNoErr(t *testing.T, err error, what string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

func mustErr(t *testing.T, err error, what string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected error", what)
	}
}

func roundTripJSON(t *testing.T, in, out any) {
	t.Helper()
	raw, err := json.Marshal(in)
	mustNoErr(t, err, "marshal")
	mustNoErr(t, json.Unmarshal(raw, out), "unmarshal")
}

func newLocalStorageService(t *testing.T, secret []byte, baseURL string) *LocalStorageService {
	t.Helper()
	return newLocalStorageServiceAt(t, t.TempDir(), secret, baseURL)
}

func newLocalStorageServiceAt(t *testing.T, baseDir string, secret []byte, baseURL string) *LocalStorageService {
	t.Helper()
	svc, err := NewLocalStorageService(baseDir, secret, baseURL)
	mustNoErr(t, err, "NewLocalStorageService")
	return svc
}

type barePlugin struct{}

func (barePlugin) Name() string        { return "bare" }
func (barePlugin) Models() []any       { return nil }
func (barePlugin) Mount(Mux, *Context) {}

type slicePrefixPlugin struct {
	name     string
	prefixes []string
}

func (p slicePrefixPlugin) Name() string        { return p.name }
func (p slicePrefixPlugin) Models() []any       { return nil }
func (p slicePrefixPlugin) Mount(Mux, *Context) {}
func (p slicePrefixPlugin) UnscopedPrefixes() []string {
	return p.prefixes
}

func assertUnscopedSliceSemantics(t *testing.T) {
	t.Helper()

	got, err := CollectUnscopedDeclarations([]Plugin{
		slicePrefixPlugin{name: "commerce", prefixes: []string{"/api/storefront", "/api/storefront"}},
		slicePrefixPlugin{name: "licensing", prefixes: []string{"/api/license"}},
	})
	if err != nil || len(got) != 2 {
		t.Fatalf("CollectUnscopedDeclarations = (%+v, %v)", got, err)
	}
	if _, err := CollectUnscopedDeclarations([]Plugin{
		slicePrefixPlugin{name: "a", prefixes: []string{"/api/storefront"}},
		slicePrefixPlugin{name: "b", prefixes: []string{"/api/storefront"}},
	}); !errors.Is(err, ErrUnscopedDuplicate) {
		t.Errorf("duplicate = %v, want ErrUnscopedDuplicate", err)
	}
	if _, err := CollectUnscopedDeclarations([]Plugin{
		slicePrefixPlugin{name: "broken", prefixes: []string{"api/broken"}},
	}); !errors.Is(err, ErrUnscopedInvalid) {
		t.Errorf("invalid = %v, want ErrUnscopedInvalid", err)
	}
	if got := UnscopedPrefixes(barePlugin{}); got != nil {
		t.Errorf("plain plugin prefixes = %v, want nil", got)
	}
}
