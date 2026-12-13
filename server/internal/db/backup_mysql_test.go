package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/octarq-org/octarq/server/config"
)

func mysqlCfg(dsn string) *config.Config {
	return &config.Config{DBDriver: "mysql", DBDSN: dsn}
}

type mysqlWant struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	Protocol string
	Socket   string
}

func (w mysqlWant) assert(t *testing.T, cfg MySQLConfig, emptyUser bool) {
	t.Helper()
	checks := []struct {
		field     string
		got, want string
	}{
		{"host", cfg.Host, w.Host},
		{"port", cfg.Port, w.Port},
		{"user", cfg.User, w.User},
		{"password", cfg.Password, w.Password},
		{"dbname", cfg.DBName, w.DBName},
		{"protocol", cfg.Protocol, w.Protocol},
		{"socket", cfg.Socket, w.Socket},
	}
	for _, c := range checks {
		if c.want != "" && c.got != c.want {
			t.Errorf("cfg.%s = %q, want %q", c.field, c.got, c.want)
		}
	}
	if emptyUser && cfg.User != "" {
		t.Errorf("cfg.user = %q, want empty", cfg.User)
	}
}

func TestParseMySQLDSN(t *testing.T) {
	cases := []struct {
		name      string
		dsn       string
		want      mysqlWant
		wantErr   bool
		emptyUser bool
	}{
		{
			name: "Standard Go DSN with TCP host and port",
			dsn:  "root:secret123@tcp(db.example.com:3307)/octarq_prod?charset=utf8mb4&parseTime=True&loc=Local",
			want: mysqlWant{Host: "db.example.com", Port: "3307", User: "root", Password: "secret123", DBName: "octarq_prod", Protocol: "tcp"},
		},
		{
			name: "Standard Go DSN with default localhost",
			dsn:  "octarq:mypassword@/octarq_db",
			want: mysqlWant{Host: "127.0.0.1", Port: "3306", User: "octarq", Password: "mypassword", DBName: "octarq_db"},
		},
		{
			name: "Standard Go DSN with Unix socket",
			dsn:  "octarq:mypass@unix(/var/run/mysqld/mysqld.sock)/octarq_db",
			want: mysqlWant{Protocol: "unix", Socket: "/var/run/mysqld/mysqld.sock", DBName: "octarq_db"},
		},
		{
			name: "URL format",
			dsn:  "mysql://admin:pass456@dbhost:3308/octarq_test?charset=utf8mb4",
			want: mysqlWant{Host: "dbhost", Port: "3308", User: "admin", Password: "pass456", DBName: "octarq_test"},
		},
		{name: "URL format parse error", dsn: "mysql://%zz", wantErr: true},
		{name: "URL format missing dbname error", dsn: "mysql://127.0.0.1/", wantErr: true},
		{name: "URL format empty host defaults to 127.0.0.1", dsn: "mysql:///dbname", want: mysqlWant{Host: "127.0.0.1", Port: "3306"}},
		{name: "Standard Go DSN with tcp() and no port", dsn: "user:pass@tcp(192.168.1.1)/dbname", want: mysqlWant{Host: "192.168.1.1", Port: "3306"}},
		{name: "Standard Go DSN with explicit tcp string no parenthesis", dsn: "tcp/dbname", want: mysqlWant{Host: "127.0.0.1", Port: "3306"}},
		{name: "Standard Go DSN with empty tcp()", dsn: "user:pass@tcp()/dbname", want: mysqlWant{Host: "127.0.0.1", Port: "3306"}},
		{name: "Standard Go DSN with implicit protocol host and port", dsn: "user:pass@192.168.1.1:3306/dbname", want: mysqlWant{Host: "192.168.1.1", Port: "3306"}},
		{name: "Standard Go DSN with implicit protocol host no port", dsn: "user:pass@192.168.1.1/dbname", want: mysqlWant{Host: "192.168.1.1", Port: "3306"}},
		{name: "Standard Go DSN with implicit protocol and port", dsn: "user:pass@192.168.1.1:3307/dbname", want: mysqlWant{Host: "192.168.1.1", Port: "3307"}},
		{name: "Standard Go DSN with explicit tcp port", dsn: "user:pass@tcp(192.168.1.1:3308)/dbname", want: mysqlWant{Host: "192.168.1.1", Port: "3308"}},
		{name: "Standard Go DSN with implicit protocol and invalid port format", dsn: "user:pass@192.168.1.1:abc/dbname", want: mysqlWant{Host: "192.168.1.1", Port: "abc"}},
		{name: "Standard Go DSN with tcp() and host without port", dsn: "user:pass@tcp(localhost)/dbname", want: mysqlWant{Host: "localhost", Port: "3306"}},
		{name: "Standard Go DSN with tcp() and invalid port format", dsn: "user:pass@tcp(192.168.1.1:abc)/dbname", want: mysqlWant{Host: "192.168.1.1", Port: "abc"}},
		{name: "Standard Go DSN with query parameters", dsn: "user:pass@/dbname?param1=value1", want: mysqlWant{DBName: "dbname"}},
		{name: "Standard Go DSN without user info", dsn: "tcp(192.168.1.1:3306)/dbname", want: mysqlWant{Host: "192.168.1.1"}, emptyUser: true},
		{name: "Standard Go DSN with just host no port", dsn: "localhost/dbname", want: mysqlWant{Host: "localhost", Port: "3306"}},
		{name: "Empty DSN error", dsn: "", wantErr: true},
		{name: "Missing dbname error", dsn: "root:secret@tcp(127.0.0.1:3306)/", wantErr: true},
		{name: "Missing slash and dbname error", dsn: "root:secret@tcp(127.0.0.1:3306)", wantErr: true},
		{name: "Missing dbname with just slash", dsn: "user:pass@/", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := ParseMySQLDSN(tc.dsn)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %s, got nil", tc.name)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			tc.want.assert(t, cfg, tc.emptyUser)
		})
	}
}

func TestBackupMySQLRunsMysqldump(t *testing.T) {
	envFile := filepath.Join(t.TempDir(), "env.txt")
	t.Setenv("MYSQL_PWD_FILE", envFile)
	installFakeTool(t, "mysqldump", `echo "MYSQL_PWD=$MYSQL_PWD" > "$MYSQL_PWD_FILE"; exit 0`)

	dsn := "root:sekrit@tcp(127.0.0.1:3306)/octarq_prod"
	if err := Backup(mysqlCfg(dsn), filepath.Join(t.TempDir(), "out.sql")); err != nil {
		t.Fatalf("Backup(mysql) with stubbed mysqldump: %v", err)
	}
	b, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatalf("read env capture: %v", err)
	}
	if !strings.Contains(string(b), "MYSQL_PWD=sekrit") {
		t.Errorf("MYSQL_PWD never reached mysqldump: %q", string(b))
	}
}

func TestRestoreMySQLRunsClient(t *testing.T) {
	envFile := filepath.Join(t.TempDir(), "env.txt")
	t.Setenv("MYSQL_PWD_FILE", envFile)
	installFakeTool(t, "mysql", `echo "MYSQL_PWD=$MYSQL_PWD" > "$MYSQL_PWD_FILE"; exit 0`)

	input := restoreInput(t, "backup.sql", "SELECT 1;")
	dsn := "root:sekrit@tcp(127.0.0.1:3306)/octarq_prod"
	if err := Restore(mysqlCfg(dsn), input); err != nil {
		t.Fatalf("Restore(mysql): %v", err)
	}
	b, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatalf("read env capture: %v", err)
	}
	if !strings.Contains(string(b), "MYSQL_PWD=sekrit") {
		t.Errorf("MYSQL_PWD never reached mysql client: %q", string(b))
	}
}

func TestMySQLBackupAndRestoreErrors(t *testing.T) {
	dir := t.TempDir()

	t.Run("Backup invalid DSN", func(t *testing.T) {
		cfg := &config.Config{
			DBDriver: "mysql",
			DBDSN:    "",
		}
		err := Backup(cfg, filepath.Join(dir, "backup.sql"))
		if err == nil || !strings.Contains(err.Error(), "invalid mysql DSN") {
			t.Fatalf("expected invalid DSN error, got %v", err)
		}
	})

	t.Run("Restore invalid DSN", func(t *testing.T) {
		input := filepath.Join(dir, "input.sql")
		if err := os.WriteFile(input, []byte("CREATE TABLE foo;"), 0644); err != nil {
			t.Fatal(err)
		}
		cfg := &config.Config{
			DBDriver: "mysql",
			DBDSN:    "",
		}
		err := Restore(cfg, input)
		if err == nil || !strings.Contains(err.Error(), "invalid mysql DSN") {
			t.Fatalf("expected invalid DSN error, got %v", err)
		}
	})

	t.Run("Restore empty file", func(t *testing.T) {
		emptyInput := filepath.Join(dir, "empty.sql")
		if err := os.WriteFile(emptyInput, []byte{}, 0644); err != nil {
			t.Fatal(err)
		}
		cfg := &config.Config{
			DBDriver: "mysql",
			DBDSN:    "root:pass@tcp(127.0.0.1:3306)/mydb",
		}
		err := Restore(cfg, emptyInput)
		if err == nil || !strings.Contains(err.Error(), "empty") {
			t.Fatalf("expected empty file error, got %v", err)
		}
	})
}
