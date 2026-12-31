package config

import (
	"bytes"
	"context"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadAutoGeneratesSecrets(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load with no secrets: %v", err)
	}
	if len(cfg.SecretKey) < MinSecretKeyLen {
		t.Errorf("auto SecretKey too short: %d bytes", len(cfg.SecretKey))
	}
	if cfg.AdminPassword == "" {
		t.Error("auto AdminPassword is empty")
	}
	for _, name := range []string{autoSecretFile, autoAdminPassFile} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("expected %s persisted: %v", name, err)
		}
	}
}

func TestLoadAutoSecretsStableAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))

	first, err := Load()
	if err != nil {
		t.Fatalf("first Load: %v", err)
	}
	second, err := Load()
	if err != nil {
		t.Fatalf("second Load: %v", err)
	}
	if first.SecretKey != second.SecretKey {
		t.Error("SecretKey rotated across restart")
	}
	if first.AdminPassword != second.AdminPassword {
		t.Error("AdminPassword rotated across restart")
	}
}

func TestLoadEnvSecretsWin(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AdminPassword != "octarq-test-pw" {
		t.Errorf("AdminPassword = %q, want env value", cfg.AdminPassword)
	}
	if _, err := os.Stat(filepath.Join(dir, autoSecretFile)); !os.IsNotExist(err) {
		t.Error("secret file should not be written when env supplies the key")
	}
}

func TestLoadRejectsBadDriver(t *testing.T) {
	t.Setenv("OCTARQ_SECRET_KEY", "s")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "invalid_driver")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for unsupported driver")
		return
	}
}

func TestLoadAcceptsMySQLDriver(t *testing.T) {
	t.Setenv("OCTARQ_SECRET_KEY", "32-bytes-very-long-secret-key-for-test!!")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "mysql")
	t.Setenv("OCTARQ_DB_DSN", "root:secret@tcp(127.0.0.1:3306)/octarq")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error for mysql driver: %v", err)
	}
	if cfg.DBDriver != "mysql" {
		t.Errorf("DBDriver = %q, want mysql", cfg.DBDriver)
	}
	if !cfg.Provisioned() {
		t.Error("expected Provisioned() to be true for mysql driver")
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	t.Setenv("OCTARQ_SECRET_KEY", "s")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Listen != ":8080" {
		t.Errorf("Listen default = %q want :8080", cfg.Listen)
	}
	if cfg.AdminUser != "admin" {
		t.Errorf("AdminUser default = %q want admin", cfg.AdminUser)
	}
	if cfg.DBDSN != "octarq.db" {
		t.Errorf("DBDSN default = %q want octarq.db", cfg.DBDSN)
	}
}

func TestSecretKeyFloor(t *testing.T) {
	cases := []struct {
		name    string
		key     string
		driver  string
		redis   string
		wantErr bool
	}{
		{name: "short key on sqlite warns only", key: "dev", driver: "sqlite", wantErr: false},
		{name: "short key on postgres is fatal", key: "dev", driver: "postgres", wantErr: true},
		{name: "short key with redis is fatal", key: "dev", driver: "sqlite", redis: "redis://localhost:6379", wantErr: true},
		{name: "long key on postgres is accepted", key: "0123456789abcdef0123456789abcdef", driver: "postgres", wantErr: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("OCTARQ_SECRET_KEY", tc.key)
			t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
			t.Setenv("OCTARQ_DB_DRIVER", tc.driver)
			t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))
			t.Setenv("OCTARQ_REDIS_URL", tc.redis)

			cfg, err := Load()
			switch {
			case tc.wantErr && err == nil:
				t.Fatalf("Load(key=%q, driver=%s, redis=%q) succeeded; expected a refusal to start", tc.key, tc.driver, tc.redis)
			case !tc.wantErr && err != nil:
				t.Fatalf("Load(key=%q, driver=%s, redis=%q) failed: %v", tc.key, tc.driver, tc.redis, err)
			}
			if err != nil {
				if !strings.Contains(err.Error(), "OCTARQ_SECRET_KEY") {
					t.Errorf("error does not name the offending variable: %v", err)
				}
				return
			}
			if want := tc.driver == "postgres" || tc.redis != ""; cfg.Provisioned() != want {
				t.Fatalf("Provisioned() = %v, want %v", cfg.Provisioned(), want)
			}
		})
	}
}

func TestLoadDropsRemovedVariables(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))
	t.Setenv("OCTARQ_BASE_URL", "not a url at all")
	t.Setenv("OCTARQ_ADMIN_HOST", "admin.example.com")
	t.Setenv("OCTARQ_SECURE_COOKIES", "true")

	if _, err := Load(); err != nil {
		t.Fatalf("Load() with the removed variables set failed: %v", err)
	}
}

func TestLoadDotEnv(t *testing.T) {
	content := `
# A comment line
export KEY1=value1
KEY2="value2"
KEY3='value3'
KEY4=value4 # another comment
`
	tmpfile, err := os.CreateTemp("", "dotenv")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatalf("Write: %v", err)
	}
	tmpfile.Close()

	os.Unsetenv("KEY1")
	os.Unsetenv("KEY2")
	os.Unsetenv("KEY3")
	os.Unsetenv("KEY4")

	if err := LoadDotEnv(tmpfile.Name()); err != nil {
		t.Fatalf("LoadDotEnv: %v", err)
	}

	if os.Getenv("KEY1") != "value1" {
		t.Errorf("KEY1 = %q, want value1", os.Getenv("KEY1"))
	}
	if os.Getenv("KEY2") != "value2" {
		t.Errorf("KEY2 = %q, want value2", os.Getenv("KEY2"))
	}
	if os.Getenv("KEY3") != "value3" {
		t.Errorf("KEY3 = %q, want value3", os.Getenv("KEY3"))
	}
	if os.Getenv("KEY4") != "value4" {
		t.Errorf("KEY4 = %q, want value4", os.Getenv("KEY4"))
	}

	if err := loadDotEnv("nonexistent_dotenv_file"); err != nil {
		t.Errorf("loadDotEnv on missing file returned error: %v", err)
	}
}

func setLevelEnv(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))
}

func TestLoadLogLevel(t *testing.T) {
	cases := []struct {
		env  string
		want string
	}{
		{"", "info"},
		{"debug", "debug"},
		{"INFO", "info"},
		{"  warn  ", "warn"},
		{"error", "error"},
	}
	for _, tc := range cases {
		t.Run("env="+tc.env, func(t *testing.T) {
			setLevelEnv(t)
			t.Setenv("OCTARQ_LOG_LEVEL", tc.env)
			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.LogLevel != tc.want {
				t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, tc.want)
			}
		})
	}
}

func TestLoadRejectsBadLogLevel(t *testing.T) {
	setLevelEnv(t)
	t.Setenv("OCTARQ_LOG_LEVEL", "noisy")
	_, err := Load()
	if err == nil {
		t.Fatal("expected a refusal to start for an unsupported log level")
		return
	}
	if !strings.Contains(err.Error(), "OCTARQ_LOG_LEVEL") {
		t.Errorf("error must name the offending variable, got: %v", err)
	}
}

func TestLogLevelFeedsSlogLogger(t *testing.T) {
	t.Setenv("OCTARQ_LOG_LEVEL", "error")
	level, err := LogLevel()
	if err != nil {
		t.Fatalf("LogLevel: %v", err)
	}
	h := slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: level})
	logger := slog.New(h)
	if logger.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("OCTARQ_LOG_LEVEL=error must drop info-level statements")
	}
	if !logger.Enabled(context.Background(), slog.LevelError) {
		t.Error("OCTARQ_LOG_LEVEL=error must keep error-level statements")
	}

	t.Setenv("OCTARQ_LOG_LEVEL", "bogus")
	if _, lerr := LogLevel(); lerr == nil {
		t.Fatal("LogLevel() with an unknown value must error, not silently default")
		return
	} else if !strings.Contains(lerr.Error(), "OCTARQ_LOG_LEVEL") {
		t.Errorf("error must name the variable, got: %v", lerr)
	}
}

func TestDevWebProxyConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "1234567890123456")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))
	t.Setenv("OCTARQ_DEV_WEB_PROXY", "http://localhost:5173")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DevWebProxy != "http://localhost:5173" {
		t.Errorf("DevWebProxy = %q, want http://localhost:5173", cfg.DevWebProxy)
	}
}

func TestDevMountProxyConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "1234567890123456")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))
	t.Setenv("OCTARQ_DEV_MOUNT_PROXY", "http://localhost:5173")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DevMountProxy != "http://localhost:5173" {
		t.Errorf("DevMountProxy = %q, want http://localhost:5173", cfg.DevMountProxy)
	}
}

func TestDevMountProxyConfigFromYAML(t *testing.T) {
	dir := t.TempDir()
	yamlPath := filepath.Join(dir, "octarq.yaml")
	if err := os.WriteFile(yamlPath, []byte("dev:\n  mount_proxy: http://localhost:5174\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OCTARQ_SECRET_KEY", "1234567890123456")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))

	cfg, err := LoadWithOptions(LoadOptions{YAMLPath: yamlPath})
	if err != nil {
		t.Fatalf("LoadWithOptions: %v", err)
	}
	if cfg.DevMountProxy != "http://localhost:5174" {
		t.Errorf("DevMountProxy = %q, want http://localhost:5174", cfg.DevMountProxy)
	}
}

func TestBackupS3Config(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "1234567890123456")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "octarq-test-pw")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BackupS3Configured() {
		t.Errorf("expected BackupS3Configured() to be false when unconfigured")
	}
	if cfg.BackupRetentionDays != 30 {
		t.Errorf("expected default retention days 30, got %d", cfg.BackupRetentionDays)
	}
	if cfg.BackupCron != "0 3 * * *" {
		t.Errorf("expected default cron '0 3 * * *', got %q", cfg.BackupCron)
	}
	if cfg.BackupS3Region != "auto" {
		t.Errorf("expected default region 'auto', got %q", cfg.BackupS3Region)
	}

	t.Setenv("OCTARQ_BACKUP_S3_ENDPOINT", "https://r2.cloudflarestorage.com")
	t.Setenv("OCTARQ_BACKUP_S3_BUCKET", "octarq-backups")
	t.Setenv("OCTARQ_BACKUP_S3_ACCESS_KEY", "test-key-id")
	t.Setenv("OCTARQ_BACKUP_S3_SECRET_KEY", "test-secret-key")
	t.Setenv("OCTARQ_BACKUP_S3_REGION", "us-east-1")
	t.Setenv("OCTARQ_BACKUP_RETENTION_DAYS", "14")
	t.Setenv("OCTARQ_BACKUP_CRON", "0 4 * * *")

	cfg2, err := Load()
	if err != nil {
		t.Fatalf("Load configured: %v", err)
	}
	if !cfg2.BackupS3Configured() {
		t.Errorf("expected BackupS3Configured() to be true")
	}
	if cfg2.BackupS3Endpoint != "https://r2.cloudflarestorage.com" {
		t.Errorf("BackupS3Endpoint = %q", cfg2.BackupS3Endpoint)
	}
	if cfg2.BackupS3Bucket != "octarq-backups" {
		t.Errorf("BackupS3Bucket = %q", cfg2.BackupS3Bucket)
	}
	if cfg2.BackupS3AccessKey != "test-key-id" {
		t.Errorf("BackupS3AccessKey = %q", cfg2.BackupS3AccessKey)
	}
	if cfg2.BackupS3SecretKey != "test-secret-key" {
		t.Errorf("BackupS3SecretKey = %q", cfg2.BackupS3SecretKey)
	}
	if cfg2.BackupS3Region != "us-east-1" {
		t.Errorf("BackupS3Region = %q", cfg2.BackupS3Region)
	}
	if cfg2.BackupRetentionDays != 14 {
		t.Errorf("BackupRetentionDays = %d, want 14", cfg2.BackupRetentionDays)
	}
	if cfg2.BackupCron != "0 4 * * *" {
		t.Errorf("BackupCron = %q, want '0 4 * * *'", cfg2.BackupCron)
	}
}

func TestAdminPasswordFloor(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))

	t.Setenv("OCTARQ_ADMIN_PASSWORD", strings.Repeat("a", MinAdminPasswordLen-1))
	if _, err := Load(); err == nil {
		t.Fatalf("Load accepted a %d-character admin password", MinAdminPasswordLen-1)
	}

	t.Setenv("OCTARQ_ADMIN_PASSWORD", strings.Repeat("a", MinAdminPasswordLen))
	if _, err := Load(); err != nil {
		t.Fatalf("Load refused a %d-character admin password: %v", MinAdminPasswordLen, err)
	}
}

func TestGeneratedAdminPasswordStaysOutOfTheLog(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCTARQ_SECRET_KEY", "")
	t.Setenv("OCTARQ_ADMIN_PASSWORD", "")
	t.Setenv("OCTARQ_DB_DRIVER", "sqlite")
	t.Setenv("OCTARQ_DB_DSN", filepath.Join(dir, "octarq.db"))

	var buf bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&buf)
	cfg, err := Load()
	log.SetOutput(previous)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if strings.Contains(buf.String(), cfg.AdminPassword) {
		t.Fatal("the generated admin password reached the log")
	}
	if !strings.Contains(buf.String(), autoAdminPassFile) {
		t.Errorf("the log must name the file that holds the password, got %q", buf.String())
	}
}
