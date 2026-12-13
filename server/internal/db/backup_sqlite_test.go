package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifySQLiteIntegrity(t *testing.T) {
	tempDir := t.TempDir()

	validDBPath := filepath.Join(tempDir, "valid.db")
	db, err := sql.Open("sqlite", validDBPath)
	if err != nil {
		t.Fatalf("Failed to open valid db: %v", err)
	}
	_, err = db.Exec("CREATE TABLE test (id INTEGER PRIMARY KEY);")
	if err != nil {
		t.Fatalf("Failed to create table in valid db: %v", err)
	}
	db.Close()

	corruptDBPath := filepath.Join(tempDir, "corrupt.db")
	corruptData := make([]byte, 100)
	for i := range corruptData {
		corruptData[i] = 0x42
	}
	if err := os.WriteFile(corruptDBPath, corruptData, 0644); err != nil {
		t.Fatalf("Failed to create corrupt db file: %v", err)
	}

	emptyDBPath := filepath.Join(tempDir, "empty.db")
	if err := os.WriteFile(emptyDBPath, []byte{}, 0644); err != nil {
		t.Fatalf("Failed to create empty db file: %v", err)
	}

	cases := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"valid database", validDBPath, false},
		{"corrupt database", corruptDBPath, true},
		{"non-existent file", filepath.Join(tempDir, "missing.db"), true},
		{"empty file", emptyDBPath, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := VerifySQLiteIntegrity(tc.path)
			if (err != nil) != tc.wantErr {
				t.Errorf("VerifySQLiteIntegrity() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
