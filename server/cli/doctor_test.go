package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/config"
)

func findCheck(t *testing.T, checks []DoctorCheck, name string) DoctorCheck {
	t.Helper()
	for _, c := range checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("check %q not found in %+v", name, checks)
	return DoctorCheck{}
}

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
	c := findCheck(t, report.Checks, "secret_key")
	if c.Status != "fail" {
		t.Fatalf("expected secret_key fail check, got %+v", c)
	}
}

func TestDoctorChecksShortSecretKey(t *testing.T) {
	dir := t.TempDir()
	shortSecret := "short-secret"

	devReport := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return shortSecret
		case "OCTARQ_DB_DSN":
			return filepath.Join(dir, "octarq.db")
		default:
			return ""
		}
	})
	if !devReport.OK {
		t.Fatalf("expected sqlite dev report to stay OK on short secret, got %+v", devReport.Checks)
	}
	devCheck := findCheck(t, devReport.Checks, "secret_key")
	if devCheck.Status != "warn" {
		t.Fatalf("expected warn for short secret in sqlite dev, got %+v", devCheck)
	}
	if !strings.Contains(devCheck.Detail, strconv.Itoa(config.MinSecretKeyLen)) {
		t.Fatalf("expected min secret length %d in detail, got %q", config.MinSecretKeyLen, devCheck.Detail)
	}
	if strings.Contains(devCheck.Detail, shortSecret) {
		t.Fatalf("secret leaked in detail: %q", devCheck.Detail)
	}

	pgReport := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return shortSecret
		case "OCTARQ_DB_DRIVER":
			return "postgres"
		case "OCTARQ_DB_DSN":
			return "postgres://user:pass@127.0.0.1:5432/octarq"
		default:
			return ""
		}
	})
	if pgReport.OK {
		t.Fatalf("expected postgres report to fail on short secret")
	}
	pgCheck := findCheck(t, pgReport.Checks, "secret_key")
	if pgCheck.Status != "fail" {
		t.Fatalf("expected fail for short secret in postgres, got %+v", pgCheck)
	}
	if strings.Contains(pgCheck.Detail, shortSecret) {
		t.Fatalf("secret leaked in detail: %q", pgCheck.Detail)
	}

	redisReport := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return shortSecret
		case "OCTARQ_DB_DSN":
			return ":memory:"
		case "OCTARQ_REDIS_URL":
			return "redis://127.0.0.1:6379/0"
		default:
			return ""
		}
	})
	if redisReport.OK {
		t.Fatalf("expected redis-provisioned report to fail on short secret")
	}
	redisSecCheck := findCheck(t, redisReport.Checks, "secret_key")
	if redisSecCheck.Status != "fail" {
		t.Fatalf("expected fail for short secret with redis, got %+v", redisSecCheck)
	}
}

func TestDoctorChecksPassWhenConfigured(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("OCTARQ_SECRET_KEY=0123456789abcdef\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	report := runDoctorChecks(envPath, func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return "0123456789abcdef"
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
	if c := findCheck(t, report.Checks, "secret_key"); c.Status != "ok" {
		t.Fatalf("expected secret_key ok, got %+v", c)
	}
	if c := findCheck(t, report.Checks, "env_file"); c.Status != "ok" {
		t.Fatalf("expected env_file ok, got %+v", c)
	}
}

func TestDoctorChecksDatabaseDriversAndSQLiteURI(t *testing.T) {
	dir := t.TempDir()
	longSecret := "0123456789abcdef0123456789abcdef"

	unsupported := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return longSecret
		case "OCTARQ_DB_DRIVER":
			return "cockroach"
		default:
			return ""
		}
	})
	if unsupported.OK {
		t.Fatalf("expected unsupported driver to fail")
	}
	if c := findCheck(t, unsupported.Checks, "database"); c.Status != "fail" {
		t.Fatalf("expected database fail, got %+v", c)
	}

	pgEmpty := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return longSecret
		case "OCTARQ_DB_DRIVER":
			return "postgres"
		default:
			return ""
		}
	})
	if pgEmpty.OK {
		t.Fatalf("expected postgres with empty DSN to fail")
	}
	if c := findCheck(t, pgEmpty.Checks, "database"); c.Status != "fail" {
		t.Fatalf("expected database fail for empty postgres DSN, got %+v", c)
	}

	pgSecretDSN := "postgres://octarq:super-secret-pg-pass@127.0.0.1:5432/octarq?sslmode=disable"
	pgConfigured := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return longSecret
		case "OCTARQ_DB_DRIVER":
			return "postgres"
		case "OCTARQ_DB_DSN":
			return pgSecretDSN
		default:
			return ""
		}
	})
	if !pgConfigured.OK {
		t.Fatalf("expected postgres with DSN to pass, got %+v", pgConfigured.Checks)
	}
	pgDBCheck := findCheck(t, pgConfigured.Checks, "database")
	if pgDBCheck.Status != "ok" {
		t.Fatalf("expected database ok, got %+v", pgDBCheck)
	}
	if strings.Contains(pgDBCheck.Detail, "super-secret-pg-pass") || strings.Contains(pgDBCheck.Detail, pgSecretDSN) {
		t.Fatalf("postgres DSN leaked in detail: %q", pgDBCheck.Detail)
	}

	uriDSN := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)", filepath.Join(dir, "octarq.db"))
	sqliteURI := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return longSecret
		case "OCTARQ_DB_DSN":
			return uriDSN
		default:
			return ""
		}
	})
	if !sqliteURI.OK {
		t.Fatalf("expected sqlite URI DSN to pass, got %+v", sqliteURI.Checks)
	}
	if c := findCheck(t, sqliteURI.Checks, "database"); c.Status != "ok" {
		t.Fatalf("expected database ok for sqlite URI, got %+v", c)
	}

	memReport := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return longSecret
		case "OCTARQ_DB_DSN":
			return "file::memory:?cache=shared"
		default:
			return ""
		}
	})
	if !memReport.OK {
		t.Fatalf("expected sqlite in-memory URI to pass, got %+v", memReport.Checks)
	}
}

func TestDoctorChecksListenAndWebhookListen(t *testing.T) {
	longSecret := "0123456789abcdef0123456789abcdef"

	for _, badListen := range []string{"bad-listen", ":99999", ":abc", ":-1"} {
		report := runDoctorChecks("", func(k string) string {
			switch k {
			case "OCTARQ_SECRET_KEY":
				return longSecret
			case "OCTARQ_LISTEN":
				return badListen
			case "OCTARQ_DB_DSN":
				return ":memory:"
			default:
				return ""
			}
		})
		if report.OK {
			t.Fatalf("expected doctor to fail for listen %q", badListen)
		}
		if c := findCheck(t, report.Checks, "listen"); c.Status != "fail" {
			t.Fatalf("expected listen fail for %q, got %+v", badListen, c)
		}
	}

	conflict := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return longSecret
		case "OCTARQ_LISTEN":
			return "127.0.0.1:8080"
		case "OCTARQ_WEBHOOK_LISTEN":
			return "0.0.0.0:8080"
		case "OCTARQ_DB_DSN":
			return ":memory:"
		default:
			return ""
		}
	})
	if conflict.OK {
		t.Fatalf("expected webhook_listen port conflict to fail")
	}
	if c := findCheck(t, conflict.Checks, "webhook_listen"); c.Status != "fail" {
		t.Fatalf("expected webhook_listen fail, got %+v", c)
	}

	distinct := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return longSecret
		case "OCTARQ_LISTEN":
			return "127.0.0.1:8080"
		case "OCTARQ_WEBHOOK_LISTEN":
			return "127.0.0.1:8081"
		case "OCTARQ_DB_DSN":
			return ":memory:"
		default:
			return ""
		}
	})
	if !distinct.OK {
		t.Fatalf("expected distinct webhook_listen port to pass, got %+v", distinct.Checks)
	}
	if c := findCheck(t, distinct.Checks, "webhook_listen"); c.Status != "ok" {
		t.Fatalf("expected webhook_listen ok, got %+v", c)
	}
}

func TestDoctorChecksInvalidAndValidRedisURL(t *testing.T) {
	longSecret := "0123456789abcdef0123456789abcdef"

	badCases := []string{
		"http://user:redis-secret-pw@127.0.0.1:6379/0",
		"redis://user:redis-secret-pw@",
		"://redis-secret-pw",
	}
	for _, badURL := range badCases {
		report := runDoctorChecks("", func(k string) string {
			switch k {
			case "OCTARQ_SECRET_KEY":
				return longSecret
			case "OCTARQ_DB_DSN":
				return ":memory:"
			case "OCTARQ_REDIS_URL":
				return badURL
			default:
				return ""
			}
		})
		if report.OK {
			t.Fatalf("expected doctor to fail for invalid redis url %q", badURL)
		}
		c := findCheck(t, report.Checks, "redis")
		if c.Status != "fail" {
			t.Fatalf("expected redis fail for %q, got %+v", badURL, c)
		}
		if strings.Contains(c.Detail, "redis-secret-pw") {
			t.Fatalf("redis password leaked in detail: %q", c.Detail)
		}
	}

	validURL := "redis://user:redis-secret-pw@127.0.0.1:6379/0"
	okReport := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return longSecret
		case "OCTARQ_DB_DSN":
			return ":memory:"
		case "OCTARQ_REDIS_URL":
			return validURL
		default:
			return ""
		}
	})
	if !okReport.OK {
		t.Fatalf("expected doctor to pass for valid redis url, got %+v", okReport.Checks)
	}
	c := findCheck(t, okReport.Checks, "redis")
	if c.Status != "ok" {
		t.Fatalf("expected redis ok, got %+v", c)
	}
	if strings.Contains(c.Detail, "redis-secret-pw") {
		t.Fatalf("redis password leaked in detail: %q", c.Detail)
	}

	unixReport := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return longSecret
		case "OCTARQ_DB_DSN":
			return ":memory:"
		case "OCTARQ_REDIS_URL":
			return "unix:///var/run/redis.sock"
		default:
			return ""
		}
	})
	if !unixReport.OK {
		t.Fatalf("expected doctor to pass for unix redis url, got %+v", unixReport.Checks)
	}
}

func TestDoctorChecksInvalidListenAndMissingDBDir(t *testing.T) {
	report := runDoctorChecks("", func(k string) string {
		switch k {
		case "OCTARQ_SECRET_KEY":
			return "0123456789abcdef"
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
	t.Setenv("OCTARQ_SECRET_KEY", "0123456789abcdef")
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

func TestDoctorCommandLoadsDotEnvAndWarnsOnLoosePermissions(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	dbPath := filepath.Join(dir, "octarq.db")
	envContent := fmt.Sprintf(`
# comment line
export OCTARQ_SECRET_KEY="0123456789abcdef0123456789abcdef"
OCTARQ_DB_DSN='%s'
OCTARQ_LISTEN=127.0.0.1:8080 # inline comment
`, dbPath)
	if err := os.WriteFile(envPath, []byte(envContent), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("OCTARQ_SECRET_KEY", "placeholder")
	os.Unsetenv("OCTARQ_SECRET_KEY")
	t.Setenv("OCTARQ_DB_DSN", "placeholder")
	os.Unsetenv("OCTARQ_DB_DSN")
	t.Setenv("OCTARQ_LISTEN", "placeholder")
	os.Unsetenv("OCTARQ_LISTEN")

	var out, errBuf bytes.Buffer
	code := Execute(context.Background(), []string{"doctor", "--json", "--env-path", envPath}, &out, &errBuf, Deps{})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stdout=%s stderr=%s)", code, out.String(), errBuf.String())
	}
	if _, exists := os.LookupEnv("OCTARQ_SECRET_KEY"); exists {
		t.Fatalf("doctor must not mutate process environment via os.Setenv")
	}

	var parsed DoctorReport
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid json output: %v\n%s", err, out.String())
	}
	if !parsed.OK {
		t.Fatalf("expected report OK, got %+v", parsed)
	}
	if c := findCheck(t, parsed.Checks, "secret_key"); c.Status != "ok" {
		t.Fatalf("expected secret_key ok from .env, got %+v", c)
	}
	envCheck := findCheck(t, parsed.Checks, "env_file")
	if envCheck.Status != "warn" || !strings.Contains(envCheck.Detail, "0600") {
		t.Fatalf("expected env_file warn recommending 0600 for 0644 file, got %+v", envCheck)
	}
}

func TestLoadDotEnvMapMissingAndDirectory(t *testing.T) {
	dir := t.TempDir()
	vals, err := loadDotEnvMap(filepath.Join(dir, "missing.env"))
	if err != nil || vals != nil {
		t.Fatalf("expected nil, nil for missing dotenv, got vals=%v err=%v", vals, err)
	}

	report := runDoctorChecks(dir, func(k string) string {
		if k == "OCTARQ_SECRET_KEY" {
			return "0123456789abcdef"
		}
		if k == "OCTARQ_DB_DSN" {
			return ":memory:"
		}
		return ""
	})
	if report.OK {
		t.Fatalf("expected doctor to fail when envPath is a directory")
	}
	if c := findCheck(t, report.Checks, "env_file"); c.Status != "fail" {
		t.Fatalf("expected env_file fail for directory, got %+v", c)
	}
}
