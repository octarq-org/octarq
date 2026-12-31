package boot

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/ipc"
	"github.com/octarq-org/octarq/server/internal/monitor"
	"github.com/octarq-org/octarq/server/plugin"
)

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	orig, had := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("Unsetenv(%q): %v", key, err)
	}
	t.Cleanup(func() {
		if had {
			_ = os.Setenv(key, orig)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}

func restoreDefaultLogger(t *testing.T) {
	t.Helper()
	orig := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(orig)
	})
}

func chdirTemp(t *testing.T) string {
	t.Helper()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir(%q): %v", dir, err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(orig)
	})
	return dir
}

type stubHealthProvider struct {
	name    string
	status  plugin.HealthStatus
	message string
}

func (p stubHealthProvider) Name() string { return p.name }

func (p stubHealthProvider) Metadata() plugin.HealthMeta {
	return plugin.HealthMeta{Category: plugin.CategoryCustom}
}

func (p stubHealthProvider) Check(context.Context) plugin.HealthResult {
	return plugin.HealthResult{
		Status:  p.status,
		Message: p.message,
	}
}

func TestSplitListen(t *testing.T) {
	cases := []struct {
		listen   string
		wantHost string
		wantPort string
	}{
		{listen: ":8080", wantHost: "", wantPort: "8080"},
		{listen: "127.0.0.1:8080", wantHost: "127.0.0.1", wantPort: "8080"},
		{listen: "0.0.0.0:443", wantHost: "0.0.0.0", wantPort: "443"},
		{listen: "[::1]:8080", wantHost: "[::1]", wantPort: "8080"},
		{listen: "localhost", wantHost: "localhost", wantPort: ""},
		{listen: "", wantHost: "", wantPort: ""},
		{listen: "127.0.0.1:", wantHost: "127.0.0.1", wantPort: ""},
	}
	for _, tc := range cases {
		host, port := SplitListen(tc.listen)
		if host != tc.wantHost || port != tc.wantPort {
			t.Errorf("SplitListen(%q) = (%q, %q), want (%q, %q)", tc.listen, host, port, tc.wantHost, tc.wantPort)
		}
	}
}

func TestApplyServerFlags(t *testing.T) {
	t.Run("no_flags", func(t *testing.T) {
		unsetEnv(t, "OCTARQ_LISTEN")
		if err := ApplyServerFlags("", "", ""); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if v, ok := os.LookupEnv("OCTARQ_LISTEN"); ok {
			t.Errorf("expected OCTARQ_LISTEN unset, got %q", v)
		}
	})

	t.Run("port_only_default_listen", func(t *testing.T) {
		unsetEnv(t, "OCTARQ_LISTEN")
		if err := ApplyServerFlags("9090", "", ""); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != ":9090" {
			t.Errorf("OCTARQ_LISTEN = %q, want :9090", got)
		}
	})

	t.Run("port_only_with_colon_prefix", func(t *testing.T) {
		t.Setenv("OCTARQ_LISTEN", "127.0.0.1:8080")
		if err := ApplyServerFlags(":9091", "", ""); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != "127.0.0.1:9091" {
			t.Errorf("OCTARQ_LISTEN = %q, want 127.0.0.1:9091", got)
		}
	})

	t.Run("host_only_default_listen", func(t *testing.T) {
		unsetEnv(t, "OCTARQ_LISTEN")
		if err := ApplyServerFlags("", "127.0.0.1", ""); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != "127.0.0.1:8080" {
			t.Errorf("OCTARQ_LISTEN = %q, want 127.0.0.1:8080", got)
		}
	})

	t.Run("host_only_preserves_existing_port", func(t *testing.T) {
		t.Setenv("OCTARQ_LISTEN", ":7070")
		if err := ApplyServerFlags("", "0.0.0.0", ""); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != "0.0.0.0:7070" {
			t.Errorf("OCTARQ_LISTEN = %q, want 0.0.0.0:7070", got)
		}
	})

	t.Run("host_with_trailing_colon", func(t *testing.T) {
		unsetEnv(t, "OCTARQ_LISTEN")
		if err := ApplyServerFlags("8181", "127.0.0.1:", ""); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != "127.0.0.1:8181" {
			t.Errorf("OCTARQ_LISTEN = %q, want 127.0.0.1:8181", got)
		}
	})

	t.Run("both_ipv4", func(t *testing.T) {
		unsetEnv(t, "OCTARQ_LISTEN")
		if err := ApplyServerFlags("9000", "10.0.0.1", ""); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != "10.0.0.1:9000" {
			t.Errorf("OCTARQ_LISTEN = %q, want 10.0.0.1:9000", got)
		}
	})

	t.Run("both_ipv6_bracketed", func(t *testing.T) {
		unsetEnv(t, "OCTARQ_LISTEN")
		if err := ApplyServerFlags("9000", "[::1]", ""); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != "[::1]:9000" {
			t.Errorf("OCTARQ_LISTEN = %q, want [::1]:9000", got)
		}
	})

	t.Run("port_only_preserves_ipv6_host", func(t *testing.T) {
		t.Setenv("OCTARQ_LISTEN", "[::1]:8080")
		if err := ApplyServerFlags("9443", "", ""); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != "[::1]:9443" {
			t.Errorf("OCTARQ_LISTEN = %q, want [::1]:9443", got)
		}
	})

	t.Run("loads_dotenv_config", func(t *testing.T) {
		unsetEnv(t, "OCTARQ_LISTEN")
		unsetEnv(t, "OCTARQ_BOOT_TEST_DOTENV")
		cfgFile := filepath.Join(t.TempDir(), "app.env")
		content := "OCTARQ_LISTEN=127.0.0.1:7777\nOCTARQ_BOOT_TEST_DOTENV=loaded\n"
		if err := os.WriteFile(cfgFile, []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		if err := ApplyServerFlags("", "", cfgFile); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != "127.0.0.1:7777" {
			t.Errorf("OCTARQ_LISTEN = %q, want 127.0.0.1:7777", got)
		}
		if got := os.Getenv("OCTARQ_BOOT_TEST_DOTENV"); got != "loaded" {
			t.Errorf("OCTARQ_BOOT_TEST_DOTENV = %q, want loaded", got)
		}
	})

	t.Run("loads_dotenv_then_overrides_port", func(t *testing.T) {
		unsetEnv(t, "OCTARQ_LISTEN")
		cfgFile := filepath.Join(t.TempDir(), "override.env")
		if err := os.WriteFile(cfgFile, []byte("OCTARQ_LISTEN=127.0.0.1:7777\n"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		if err := ApplyServerFlags("8888", "", cfgFile); err != nil {
			t.Fatalf("ApplyServerFlags returned error: %v", err)
		}
		if got := os.Getenv("OCTARQ_LISTEN"); got != "127.0.0.1:8888" {
			t.Errorf("OCTARQ_LISTEN = %q, want 127.0.0.1:8888", got)
		}
	})

	t.Run("config_directory_fails", func(t *testing.T) {
		err := ApplyServerFlags("", "", t.TempDir())
		if err == nil {
			t.Fatal("expected error when --config points to a directory")
		}
		if !strings.Contains(err.Error(), "load --config") {
			t.Errorf("unexpected error message: %v", err)
		}
	})
}

func TestConfigureLogger(t *testing.T) {
	restoreDefaultLogger(t)

	for _, lvl := range []string{"", "debug", "info", "warn", "error", "WARN"} {
		t.Run("valid_"+lvl, func(t *testing.T) {
			t.Setenv("OCTARQ_LOG_LEVEL", lvl)
			var buf bytes.Buffer
			if err := ConfigureLogger(&buf); err != nil {
				t.Fatalf("ConfigureLogger(%q) error = %v", lvl, err)
			}
			slog.Error("logger-probe")
			if !strings.Contains(buf.String(), "logger-probe") {
				t.Errorf("expected log output to contain logger-probe, got %q", buf.String())
			}
		})
	}

	t.Run("invalid_level", func(t *testing.T) {
		t.Setenv("OCTARQ_LOG_LEVEL", "verbose")
		var buf bytes.Buffer
		err := ConfigureLogger(&buf)
		if err == nil {
			t.Fatal("expected error for invalid OCTARQ_LOG_LEVEL")
		}
		if !strings.Contains(err.Error(), "OCTARQ_LOG_LEVEL") {
			t.Errorf("unexpected error: %v", err)
		}
	})
}

func TestComposePlugins(t *testing.T) {
	base := ComposePlugins(nil)
	if len(base) == 0 {
		t.Fatal("expected builtin plugins from ComposePlugins(nil)")
	}
	withExtra := ComposePlugins([]plugin.Plugin{samplePlugin{}})
	if len(withExtra) != len(base)+1 {
		t.Fatalf("len(ComposePlugins(extra)) = %d, want %d", len(withExtra), len(base)+1)
	}
	if withExtra[len(withExtra)-1].Name() != "sample-boot" {
		t.Errorf("last plugin = %q, want sample-boot", withExtra[len(withExtra)-1].Name())
	}
}

func TestRunEdgeCases(t *testing.T) {
	restoreDefaultLogger(t)
	chdirTemp(t)
	t.Setenv("OCTARQ_SECRET_KEY", "boot-run-edge-secret-key-32-bytes!!")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "boot-run-edge-admin-password-123")

	t.Run("openapi_extra_args", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := Run(context.Background(), []string{"openapi", "extra"}, &out, &errb, Options{Name: "mycli"})
		if code != 2 {
			t.Fatalf("Run openapi extra = %d, want 2", code)
		}
		if !strings.Contains(errb.String(), "mycli openapi: unexpected arguments: extra") {
			t.Errorf("stderr = %q, want unexpected arguments message", errb.String())
		}
	})

	t.Run("server_extra_args", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := Run(context.Background(), []string{"server", "extra"}, &out, &errb, Options{Name: "mycli"})
		if code != 2 {
			t.Fatalf("Run server extra = %d, want 2", code)
		}
		if !strings.Contains(errb.String(), "mycli server: unexpected arguments: extra") {
			t.Errorf("stderr = %q, want unexpected arguments message", errb.String())
		}
	})

	t.Run("server_unknown_flag", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := Run(context.Background(), []string{"server", "--not-a-flag"}, &out, &errb, Options{Name: "mycli"})
		if code != 2 {
			t.Fatalf("Run server --not-a-flag = %d, want 2", code)
		}
		if errb.Len() == 0 {
			t.Error("expected flag parse error on stderr")
		}
	})

	t.Run("server_config_error", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := Run(context.Background(), []string{"server", "--config", t.TempDir()}, &out, &errb, Options{Name: "mycli"})
		if code != 1 {
			t.Fatalf("Run server --config dir = %d, want 1", code)
		}
		if !strings.Contains(errb.String(), "load --config") {
			t.Errorf("stderr = %q, want load --config error", errb.String())
		}
	})

	t.Run("default_version_when_nil", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := Run(context.Background(), []string{"--version"}, &out, &errb, Options{})
		if code != 0 {
			t.Fatalf("Run --version = %d, want 0", code)
		}
		info := config.Get()
		want := fmt.Sprintf("octarq %s (commit %s, built %s)", info.Version, info.Commit, info.BuiltAt)
		if strings.TrimSpace(out.String()) != want {
			t.Errorf("version output = %q, want %q", strings.TrimSpace(out.String()), want)
		}

		out.Reset()
		code = Run(context.Background(), []string{"-version"}, &out, &errb, Options{Name: "customapp"})
		if code != 0 {
			t.Fatalf("Run -version = %d, want 0", code)
		}
		wantCustom := fmt.Sprintf("customapp %s (commit %s, built %s)", info.Version, info.Commit, info.BuiltAt)
		if strings.TrimSpace(out.String()) != wantCustom {
			t.Errorf("custom version output = %q, want %q", strings.TrimSpace(out.String()), wantCustom)
		}
	})

	t.Run("custom_and_default_name_in_usage", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := Run(context.Background(), []string{"--help"}, &out, &errb, Options{Name: "customapp"})
		if code != 0 {
			t.Fatalf("Run --help = %d, want 0", code)
		}
		if !strings.Contains(out.String(), "usage: customapp [command]") {
			t.Errorf("usage output = %q, want customapp name", out.String())
		}

		out.Reset()
		code = Run(context.Background(), []string{"-h"}, &out, &errb, Options{})
		if code != 0 {
			t.Fatalf("Run -h = %d, want 0", code)
		}
		if !strings.Contains(out.String(), "usage: octarq [command]") {
			t.Errorf("usage output = %q, want default octarq name", out.String())
		}
	})

	t.Run("mcp_invalid_log_level", func(t *testing.T) {
		t.Setenv("OCTARQ_LOG_LEVEL", "invalid-level")
		var out, errb bytes.Buffer
		code := Run(context.Background(), []string{"mcp"}, &out, &errb, Options{Name: "mycli"})
		if code != 1 {
			t.Fatalf("Run mcp invalid log level = %d, want 1", code)
		}
		if !strings.Contains(errb.String(), "OCTARQ_LOG_LEVEL") {
			t.Errorf("stderr = %q, want OCTARQ_LOG_LEVEL error", errb.String())
		}
	})

	t.Run("no_args_invalid_log_level", func(t *testing.T) {
		t.Setenv("OCTARQ_LOG_LEVEL", "invalid-level")
		var out, errb bytes.Buffer
		code := Run(context.Background(), nil, &out, &errb, Options{Name: "mycli"})
		if code != 1 {
			t.Fatalf("Run no args invalid log level = %d, want 1", code)
		}
		if !strings.Contains(errb.String(), "OCTARQ_LOG_LEVEL") {
			t.Errorf("stderr = %q, want OCTARQ_LOG_LEVEL error", errb.String())
		}
	})

	t.Run("no_args_invalid_db_driver", func(t *testing.T) {
		t.Setenv("OCTARQ_LOG_LEVEL", "info")
		t.Setenv("OCTARQ_DB_DRIVER", "invalid-driver")
		var out, errb bytes.Buffer
		code := Run(context.Background(), nil, &out, &errb, Options{Name: "mycli"})
		if code != 1 {
			t.Fatalf("Run no args invalid db driver = %d, want 1", code)
		}
	})
}

func TestRunOpenAPIFailure(t *testing.T) {
	t.Setenv("OCTARQ_DB_DRIVER", "invalid-driver")
	var out bytes.Buffer
	if code := RunOpenAPI(&out, nil); code != 1 {
		t.Fatalf("RunOpenAPI with invalid driver = %d, want 1", code)
	}
}

func TestNewIPCDaemon(t *testing.T) {
	restoreDefaultLogger(t)
	tmp := chdirTemp(t)
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(tmp, "ipc.db"))
	t.Setenv("OCTARQ_SECRET_KEY", "boot-ipc-secret-key-32-bytes-long!!")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "boot-ipc-admin-password-123456")

	d := NewIPCDaemon("1.2.3", func() *monitor.Collector { return nil })
	if d.Version != "1.2.3" {
		t.Errorf("Version = %q, want 1.2.3", d.Version)
	}
	if d.Started.IsZero() {
		t.Error("expected Started timestamp to be populated")
	}

	t.Run("reload_success", func(t *testing.T) {
		t.Setenv("OCTARQ_LOG_LEVEL", "debug")
		applied, err := d.OnReload(context.Background())
		if err != nil {
			t.Fatalf("OnReload returned error: %v", err)
		}
		if len(applied) != 1 || applied[0] != "log.level" {
			t.Errorf("OnReload applied = %v, want [log.level]", applied)
		}
	})

	t.Run("reload_invalid_log_level", func(t *testing.T) {
		t.Setenv("OCTARQ_LOG_LEVEL", "bogus")
		if _, err := d.OnReload(context.Background()); err == nil {
			t.Fatal("expected OnReload to fail on invalid OCTARQ_LOG_LEVEL")
		}
	})

	t.Run("metrics_nil_collector", func(t *testing.T) {
		rep, err := d.OnMetrics(context.Background())
		if err != nil {
			t.Fatalf("OnMetrics returned error: %v", err)
		}
		if rep.Overall != "unknown" {
			t.Errorf("Overall = %q, want unknown", rep.Overall)
		}
		if len(rep.Providers) != 0 {
			t.Errorf("Providers = %v, want empty", rep.Providers)
		}
	})

	t.Run("metrics_with_collector", func(t *testing.T) {
		col := monitor.NewCollector(
			time.Minute,
			stubHealthProvider{name: "db", status: plugin.HealthOK, message: "healthy"},
			stubHealthProvider{name: "disk", status: plugin.HealthWarn, message: "85% used"},
		)
		dCol := NewIPCDaemon("1.2.3", func() *monitor.Collector { return col })
		rep, err := dCol.OnMetrics(context.Background())
		if err != nil {
			t.Fatalf("OnMetrics returned error: %v", err)
		}
		if rep.Overall != string(plugin.HealthWarn) {
			t.Errorf("Overall = %q, want %q", rep.Overall, plugin.HealthWarn)
		}
		if rep.CheckedAt == "" {
			t.Error("expected non-empty CheckedAt")
		}
		if len(rep.Providers) != 2 {
			t.Fatalf("len(Providers) = %d, want 2", len(rep.Providers))
		}
		byName := make(map[string]ipc.ProviderMetric, len(rep.Providers))
		for _, p := range rep.Providers {
			byName[p.Name] = p
		}
		if got := byName["db"]; got.Status != string(plugin.HealthOK) || got.Detail != "healthy" {
			t.Errorf("db metric = %+v, want status=ok detail=healthy", got)
		}
		if got := byName["disk"]; got.Status != string(plugin.HealthWarn) || got.Detail != "85% used" {
			t.Errorf("disk metric = %+v, want status=warn detail=85%% used", got)
		}
	})
}

func TestStartIPCDaemon(t *testing.T) {
	restoreDefaultLogger(t)

	t.Run("listen_error", func(t *testing.T) {
		blocker := filepath.Join(t.TempDir(), "not-a-dir")
		if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		t.Setenv("OCTARQ_IPC_SOCKET", filepath.Join(blocker, "run.sock"))
		StartIPCDaemon(context.Background(), "1.0.0", func() *monitor.Collector { return nil })
	})

	t.Run("serves_status_and_metrics", func(t *testing.T) {
		sockDir, err := os.MkdirTemp("", "oipc-")
		if err != nil {
			t.Fatalf("MkdirTemp: %v", err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
		sockPath := filepath.Join(sockDir, "run.sock")
		t.Setenv("OCTARQ_IPC_SOCKET", sockPath)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		StartIPCDaemon(ctx, "2.3.4", func() *monitor.Collector { return nil })

		client := ipc.NewClient(sockPath)
		reqCtx, reqCancel := context.WithTimeout(ctx, 5*time.Second)
		defer reqCancel()

		st, err := client.Status(reqCtx)
		if err != nil {
			t.Fatalf("client.Status: %v", err)
		}
		if st.Version != "2.3.4" {
			t.Errorf("Status.Version = %q, want 2.3.4", st.Version)
		}
		if st.PID <= 0 {
			t.Errorf("Status.PID = %d, want > 0", st.PID)
		}

		m, err := client.Metrics(reqCtx)
		if err != nil {
			t.Fatalf("client.Metrics: %v", err)
		}
		if m.Overall != "unknown" {
			t.Errorf("Metrics.Overall = %q, want unknown", m.Overall)
		}
	})
}

func TestRunDBMigrateStatusAndDryRun(t *testing.T) {
	restoreDefaultLogger(t)
	chdirTemp(t)
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", "boot-db-status.db")
	t.Setenv("OCTARQ_STORAGE_DIR", "storage")
	t.Setenv("OCTARQ_SECRET_KEY", "boot-run-edge-secret-key-32-bytes!!")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "boot-run-edge-admin-password-123")

	var out, errb bytes.Buffer
	code := Run(context.Background(), []string{"db", "migrate", "status"}, &out, &errb, Options{Name: "mycli"})
	if code != 0 {
		t.Fatalf("db migrate status exit = %d, stderr=%q", code, errb.String())
	}
	for _, want := range []string{"schema version: 0 -> 2 (upgrade pending)", "plugin migrations: none"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("status output missing %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	errb.Reset()
	code = Run(context.Background(), []string{"db", "migrate", "up", "--dry-run"}, &out, &errb, Options{Name: "mycli"})
	if code != 0 {
		t.Fatalf("db migrate up --dry-run exit = %d, stderr=%q", code, errb.String())
	}
	for _, want := range []string{"dry run: no changes applied", "would apply schema upgrade: 0 -> 2"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("dry-run output missing %q:\n%s", want, out.String())
		}
	}
}
