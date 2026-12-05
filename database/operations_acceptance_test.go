package database_test

import (
	"database/sql"
	"io"
	"log/slog"
	"testing"

	"sqlkv/database"

	_ "github.com/mattn/go-sqlite3"
)

func TestDbSetKeyEmptyKeyAcceptance(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("AC-2: empty key returns error and writes no row", func(t *testing.T) {
		db, err := sql.Open("sqlite3", ":memory:")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		db.SetMaxOpenConns(1)
		if _, err := db.Exec(`CREATE TABLE kv (id INTEGER PRIMARY KEY, key TEXT NOT NULL, value TEXT, value_type TEXT,
			expires_in TIMESTAMP DEFAULT NULL);
			CREATE UNIQUE INDEX idx_kv_key ON kv(key);`); err != nil {
			t.Fatal(err)
		}
		if _, err := database.DbSetKey(logger, db, "", "x", 0); err == nil {
			t.Fatal("expected error for empty key")
		}
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM kv").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("expected 0 rows, got %d", n)
		}
	})

	t.Run("AC-2: empty key does not touch the database", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("touched the database: %v", r)
			}
		}()
		if _, err := database.DbSetKey(logger, nil, "", "x", 0); err == nil {
			t.Fatal("expected error")
		}
	})
}
