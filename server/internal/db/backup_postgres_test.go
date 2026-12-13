package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/config"
	"github.com/octarq-org/octarq/server/internal/models"
)

func installFakeTool(t *testing.T, name, script string) string {
	t.Helper()
	bin := t.TempDir()
	path := filepath.Join(bin, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatalf("write fake tool: %v", err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	return path
}

func postgresCfg(dsn string) *config.Config {
	return &config.Config{DBDriver: "postgres", DBDSN: dsn}
}

func TestBackupPostgresRunsPgDump(t *testing.T) {
	envFile := filepath.Join(t.TempDir(), "env.txt")
	t.Setenv("PGPASSWORD_FILE", envFile)
	installFakeTool(t, "pg_dump", `echo "PGPW=$PGPASSWORD" > "$PGPASSWORD_FILE"; exit 0`)

	dsn := "postgres://admin:sekrit@db.internal:5433/proddb?sslmode=require"
	if err := Backup(postgresCfg(dsn), filepath.Join(t.TempDir(), "out.sql")); err != nil {
		t.Fatalf("Backup(postgres) with stubbed pg_dump: %v", err)
	}
	b, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatalf("read env capture: %v", err)
	}
	if !strings.Contains(string(b), "PGPW=sekrit") {
		t.Errorf("PGPASSWORD never reached the tool: %q", string(b))
	}
}

func TestBackupAndRestoreToolErrors(t *testing.T) {
	cases := []struct {
		name    string
		driver  string
		binary  string
		script  string
		path    string
		dsn     string
		want    string
		restore bool
	}{
		{"postgres backup tool failure", "postgres", "pg_dump", `echo "cannot connect" >&2; exit 1`, "", "postgres://u:p@h/db", "pg_dump failed", false},
		{"postgres backup tool missing", "postgres", "", "", "/nonexistent-bin", "postgres://u:p@h/db", "pg_dump", false},
		{"postgres backup invalid DSN", "postgres", "pg_dump", "exit 0", "", "host=localhost user=x", "invalid postgres DSN", false},
		{"postgres restore tool failure", "postgres", "psql", `echo "syntax error" >&2; exit 1`, "", "postgres://u:p@h/db", "restore failed", true},
		{"postgres restore tool missing", "postgres", "", "", "/nonexistent-bin", "postgres://u:p@h/db", "psql", true},
		{"postgres restore invalid DSN", "postgres", "psql", "exit 0", "", "host=localhost user=x", "invalid postgres DSN", true},
		{"mysql backup tool failure", "mysql", "mysqldump", `echo "cannot connect" >&2; exit 1`, "", "root:pass@tcp(127.0.0.1:3306)/db", "mysqldump failed", false},
		{"mysql backup tool missing", "mysql", "", "", "/nonexistent-bin", "root:pass@tcp(127.0.0.1:3306)/db", "mysqldump", false},
		{"mysql restore tool failure", "mysql", "mysql", `echo "access denied" >&2; exit 1`, "", "root:pass@tcp(127.0.0.1:3306)/db", "mysql restore failed", true},
		{"mysql restore tool missing", "mysql", "", "", "/nonexistent-bin", "root:pass@tcp(127.0.0.1:3306)/db", "mysql", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.path != "" {
				t.Setenv("PATH", tc.path)
			} else {
				installFakeTool(t, tc.binary, tc.script)
			}
			cfg := &config.Config{DBDriver: tc.driver, DBDSN: tc.dsn}
			var err error
			if tc.restore {
				err = Restore(cfg, restoreInput(t, "backup.sql", "SELECT 1;"))
			} else {
				err = Backup(cfg, filepath.Join(t.TempDir(), "out.sql"))
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}

func restoreInput(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRestorePostgresPlainSQL(t *testing.T) {
	installFakeTool(t, "psql", "exit 0")
	input := restoreInput(t, "backup.sql", "SELECT 1;")
	if err := Restore(postgresCfg("postgres://u:p@h/db"), input); err != nil {
		t.Fatalf("Restore(postgres/sql): %v", err)
	}
}

func TestRestorePostgresDumpFile(t *testing.T) {
	installFakeTool(t, "pg_restore", "exit 0")
	input := restoreInput(t, "backup.dump", "binary-ish")
	if err := Restore(postgresCfg("postgres://u:p@h/db"), input); err != nil {
		t.Fatalf("Restore(postgres/dump): %v", err)
	}
}

func TestRestorePostgresResetPasswordEnv(t *testing.T) {
	envFile := filepath.Join(t.TempDir(), "env.txt")
	t.Setenv("PG_ENV_FILE", envFile)
	t.Setenv("PGSSLMODE_INIT", "verified")
	installFakeTool(t, "psql", `
echo "PGPW=$PGPASSWORD" > "$PG_ENV_FILE";
echo "SSLMODE=$PGSSLMODE" >> "$PG_ENV_FILE";
exit 0`)
	input := restoreInput(t, "backup.sql", "SELECT 1;")
	dsn := "host=localhost port=5432 user=admin password=bootstrapped dbname=octarq sslmode=verify-full"
	if err := Restore(postgresCfg(dsn), input); err != nil {
		t.Fatalf("Restore with env capture: %v", err)
	}
	b, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "PGPW=bootstrapped") || !strings.Contains(string(b), "SSLMODE=verify-full") {
		t.Errorf("env not propagated to psql: %q", string(b))
	}
}

func TestBackupSQLiteWritesIntoNestedDir(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "src.db")
	type Row struct {
		ID   uint `gorm:"primaryKey"`
		Name string
	}
	seedSQLiteFile(t, dbPath, []any{&Row{}}, &Row{Name: "nested"})

	out := filepath.Join(t.TempDir(), "sub/dir", "o'bri'en.db")
	if err := Backup(&config.Config{DBDriver: "sqlite", DBDSN: dbPath}, out); err != nil {
		t.Fatalf("Backup into nested dir: %v", err)
	}
	if err := VerifySQLiteIntegrity(out); err != nil {
		t.Fatalf("backed-up db failed integrity: %v", err)
	}
}

func TestBackupSQLiteErrors(t *testing.T) {
	dir := t.TempDir()

	blocker := filepath.Join(dir, "afile")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := backupSQLite(filepath.Join(dir, "src.db"), filepath.Join(blocker, "nested", "out.db"))
	if err == nil || !strings.Contains(err.Error(), "create backup directory") {
		t.Fatalf("expected mkdir error, got %v", err)
	}

	locked := filepath.Join(dir, "locked")
	if err := os.Mkdir(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(locked, 0o755)

	src := filepath.Join(dir, "src.db")
	seedSQLiteFile(t, src, []any{&models.Setting{}})

	err = backupSQLite(src, filepath.Join(locked, "out.db"))
	if err == nil || !strings.Contains(err.Error(), "VACUUM INTO failed") {
		t.Fatalf("expected VACUUM error, got %v", err)
	}
}

func TestRestoreSQLiteDSNWithParams(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src.db")
	type Row struct {
		ID   uint `gorm:"primaryKey"`
		Name string
	}
	seedSQLiteFile(t, src, []any{&Row{}}, &Row{Name: "v1"})

	backupPath := filepath.Join(t.TempDir(), "backup.db")
	if err := Backup(&config.Config{DBDriver: "sqlite", DBDSN: src}, backupPath); err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(t.TempDir(), "restored.db")
	targetDSN := target + "?_pragma=busy_timeout(5000)"
	if err := Restore(&config.Config{DBDriver: "sqlite", DBDSN: targetDSN}, backupPath); err != nil {
		t.Fatalf("Restore with DSN params: %v", err)
	}
	rdb := openTestGORM(t, target)
	var r Row
	if err := rdb.First(&r).Error; err != nil || r.Name != "v1" {
		t.Errorf("restored row = %+v, err=%v", r, err)
	}
}

func TestRestoreSQLiteCopyFailure(t *testing.T) {
	src := filepath.Join(t.TempDir(), "src.db")
	seedSQLiteFile(t, src, []any{&models.Setting{}})

	backupPath := filepath.Join(t.TempDir(), "backup.db")
	if err := Backup(&config.Config{DBDriver: "sqlite", DBDSN: src}, backupPath); err != nil {
		t.Fatal(err)
	}

	blocker := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Restore(&config.Config{DBDriver: "sqlite", DBDSN: filepath.Join(blocker, "t.db")}, backupPath)
	if err == nil {
		t.Fatal("expected copy failure, got nil")
		return
	}
}

func TestRestoreMoreEdgeCases(t *testing.T) {
	dir := t.TempDir()

	existing := filepath.Join(dir, "input.sql")
	if err := os.WriteFile(existing, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Restore(&config.Config{DBDriver: "invalid"}, existing)
	if err == nil || !strings.Contains(err.Error(), "unsupported driver") {
		t.Fatalf("expected unsupported-driver error, got %v", err)
	}

	emptyFile := filepath.Join(dir, "empty.sql")
	if err := os.WriteFile(emptyFile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	err = Restore(&config.Config{DBDriver: "sqlite"}, emptyFile)
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("expected empty-input error, got %v", err)
	}

	direntry := filepath.Join(dir, "src.db")
	if err := os.Mkdir(direntry, 0o755); err != nil {
		t.Fatal(err)
	}
	err = backupSQLite(direntry, filepath.Join(dir, "out.db"))
	if err == nil || !strings.Contains(err.Error(), "open sqlite db") {
		t.Fatalf("expected open error for directory DSN, got %v", err)
	}
}

func TestCopyFileErrors(t *testing.T) {
	if err := copyFile(filepath.Join(t.TempDir(), "missing"), filepath.Join(t.TempDir(), "x")); err == nil {
		t.Error("copyFile of a missing source must error")
	}
	src := filepath.Join(t.TempDir(), "src")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(src, filepath.Join(blocker, "dest")); err == nil {
		t.Error("copyFile with unwritable destination must error")
	}
}

func TestVerifySQLiteIntegrityOnDirectory(t *testing.T) {
	err := VerifySQLiteIntegrity(t.TempDir())
	if err == nil {
		t.Fatal("VerifySQLiteIntegrity on a directory must error")
		return
	}
}

func TestOpenPostgresConnectsOrFails(t *testing.T) {
	_, err := Open(&config.Config{
		DBDriver: "postgres",
		DBDSN:    "postgres://u:p@127.0.0.1:1/nonexistent?sslmode=disable",
	})
	if err == nil {
		t.Error("Open with unreachable postgres must error")
	}
}
