package database_test

import (
	"database/sql"
	"io"
	"log/slog"
	"testing"

	"sqlkv/database"

	_ "github.com/mattn/go-sqlite3"
)

func TestDbSetKeyNonEmptyCharacterization(t *testing.T) {
	t.Run("AC-3: non-empty key is stored and readable", func(t *testing.T) {
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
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
		if _, err := database.DbSetKey(logger, db, "k", "v", 0); err != nil {
			t.Fatal(err)
		}
		got, err := database.DbGetKey(logger, db, "k")
		if err != nil || got != "v" {
			t.Fatalf("got %v %v", got, err)
		}
	})
}
