package handlers_test

import (
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sqlkv/handlers"

	"github.com/labstack/echo"
	_ "github.com/mattn/go-sqlite3"
)

func newDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`CREATE TABLE kv (id INTEGER PRIMARY KEY, key TEXT NOT NULL, value TEXT, value_type TEXT,
		expires_in TIMESTAMP DEFAULT NULL, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP);
		CREATE UNIQUE INDEX idx_kv_key ON kv(key);`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func post(t *testing.T, db *sql.DB, body string) *httptest.ResponseRecorder {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/kv/set", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if err := handlers.SetKey(db, logger)(c); err != nil {
		e.HTTPErrorHandler(err, c)
	}
	return rec
}

func rowCount(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM kv").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func assertRejected(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", rec.Code, rec.Body.String())
	}
	var m map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if m["message"] != "key must not be empty" {
		t.Fatalf("unexpected message %q", m["message"])
	}
}

func TestSetKeyEmptyKeyAcceptance(t *testing.T) {
	t.Run("AC-1: empty key returns 400 with message", func(t *testing.T) {
		db := newDB(t)
		assertRejected(t, post(t, db, `{"key":"","value":"x"}`))
	})
	t.Run("AC-1: missing key returns 400 with message", func(t *testing.T) {
		db := newDB(t)
		assertRejected(t, post(t, db, `{"value":"x"}`))
	})
	t.Run("AC-2: rejected empty-key requests write nothing", func(t *testing.T) {
		db := newDB(t)
		post(t, db, `{"key":"","value":"x"}`)
		post(t, db, `{"value":"x"}`)
		if n := rowCount(t, db); n != 0 {
			t.Fatalf("expected 0 rows, got %d", n)
		}
	})
}
