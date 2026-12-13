package config_test

import (
	"testing"

	"github.com/octarq-org/octarq/server/config"
)

func TestGet(t *testing.T) {
	info := config.Get()
	if info.Version != config.Version {
		t.Fatalf("expected version %q, got %q", config.Version, info.Version)
	}
	if info.Commit != config.Commit {
		t.Fatalf("expected commit %q, got %q", config.Commit, info.Commit)
	}
	if info.BuiltAt != config.BuiltAt {
		t.Fatalf("expected builtAt %q, got %q", config.BuiltAt, info.BuiltAt)
	}
}
