package app

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func TestWrapMigrationErr(t *testing.T) {
	base := errors.New("boom")

	if got := wrapMigrationErr(nil, "/tmp/backup.db"); got != nil {
		t.Fatalf("expected nil error, got %v", got)
	}
	if got := wrapMigrationErr(base, ""); got != base {
		t.Fatalf("expected unwrapped error when backupPath is empty, got %v", got)
	}
	got := wrapMigrationErr(base, "/tmp/octarq-premigrate-20261231.db")
	if !errors.Is(got, base) {
		t.Fatalf("expected wrapped error to preserve base error, got %v", got)
	}
	if !strings.Contains(got.Error(), "/tmp/octarq-premigrate-20261231.db") {
		t.Fatalf("expected error %q to contain backup path", got.Error())
	}
}

func TestLogMigrationBackup(t *testing.T) {
	cases := []struct {
		name               string
		upgrade            bool
		pendingPluginCount int
		backupPath         string
		wantSubstr         string
		notWantSubstr      string
	}{
		{
			name:               "schema upgrade",
			upgrade:            true,
			pendingPluginCount: 0,
			backupPath:         "/tmp/backup.db",
			wantSubstr:         "schema upgrade applied. Do not start the previous release on this database. Restore the backup to roll back.",
		},
		{
			name:               "plugin migrations only",
			upgrade:            false,
			pendingPluginCount: 2,
			backupPath:         "/tmp/plugin-backup.db",
			wantSubstr:         "plugin migrations applied. Restore the backup to roll back.",
			notWantSubstr:      "schema upgrade applied",
		},
		{
			name:               "empty backup path",
			upgrade:            true,
			pendingPluginCount: 1,
			backupPath:         "",
			notWantSubstr:      "applied",
		},
	}

	prev := slog.Default()
	defer slog.SetDefault(prev)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))

			logMigrationBackup(tc.upgrade, tc.pendingPluginCount, tc.backupPath)

			out := buf.String()
			if tc.wantSubstr != "" && !strings.Contains(out, tc.wantSubstr) {
				t.Fatalf("expected log %q to contain %q", out, tc.wantSubstr)
			}
			if tc.notWantSubstr != "" && strings.Contains(out, tc.notWantSubstr) {
				t.Fatalf("expected log %q not to contain %q", out, tc.notWantSubstr)
			}
			if tc.backupPath != "" && tc.wantSubstr != "" && !strings.Contains(out, tc.backupPath) {
				t.Fatalf("expected log %q to contain backup path %q", out, tc.backupPath)
			}
		})
	}
}
