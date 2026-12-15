package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorChecksFailWithoutSecretKey(t *testing.T) {
	dir := t.TempDir()
	report := runDoctorChecks(filepath.Join(dir, ".env"), func(k string) string {
		if k == "OCTARQ_DB_DSN" {
			return filepath.Join(dir, "octarq.db")
		}
		return ""
	})
	if report.OK {
		t.Fatalf("expected doctor to fail when OCTARQ_SECRET_KEY is missing")
	}
	foundFail := false
	for _, c := range report.Checks {
		if c.Name == "secret_key" && c.Status == "fail" {
			foundFail = true
		}
	}
	if !foundFail {
		t.Fatalf("expected secret_key fail check, got %+v", report.Checks)
	}
}

func TestDoctorChecksPassWhenConfigured(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("OCTARQ_SECRET_KEY=test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	report := runDoctorChecks(envPath, func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return "test-secret"
		case "OCTARQ_LISTEN":
			return "127.0.0.1:8080"
		case "OCTARQ_DB_DSN":
			return filepath.Join(dir, "octarq.db")
		default:
			return ""
		}
	})
	if !report.OK {
		t.Fatalf("expected doctor to pass, got %+v", report.Checks)
	}
}

func TestDoctorChecksInvalidListenAndMissingDBDir(t *testing.T) {
	report := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return "test-secret"
		case "OCTARQ_LISTEN":
			return "bad-listen"
		case "OCTARQ_DB_DSN":
			return "/nonexistent-octarq-dir-xyz/octarq.db"
		default:
			return ""
		}
	})
	if report.OK {
		t.Fatalf("expected doctor to fail on invalid listen and missing db dir")
	}
	fails := map[string]bool{}
	for _, c := range report.Checks {
		if c.Status == "fail" {
			fails[c.Name] = true
		}
	}
	if !fails["listen"] || !fails["database"] {
		t.Fatalf("expected listen and database failures, got %+v", report.Checks)
	}
}

func TestDoctorCommandJSONOutput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "test-secret")
	t.Setenv("OCTARQ_LISTEN", ":8080")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))

	var out, errBuf bytes.Buffer
	code := Execute(context.Background(), []string{"doctor", "--json", "--env-path", filepath.Join(dir, ".env")}, &out, &errBuf, Deps{})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%s)", code, errBuf.String())
	}
	var parsed DoctorReport
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid json output: %v\n%s", err, out.String())
	}
	if !parsed.OK || len(parsed.Checks) == 0 {
		t.Fatalf("unexpected report: %+v", parsed)
	}
}

func TestDoctorCommandTextOutputFailsWithoutSecret(t *testing.T) {
	t.Setenv("OCTARQ_SECRET_KEY", "")
	var out, errBuf bytes.Buffer
	code := Execute(context.Background(), []string{"doctor"}, &out, &errBuf, Deps{})
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.Contains(out.String(), "[FAIL] secret_key") {
		t.Fatalf("expected FAIL line for secret_key, got %q", out.String())
	}
}
