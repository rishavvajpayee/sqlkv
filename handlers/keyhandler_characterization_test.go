package handlers_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestSetKeyNonEmptyKeyCharacterization(t *testing.T) {
	t.Run("AC-3: non-empty key still succeeds", func(t *testing.T) {
		db := newDB(t)
		rec := post(t, db, `{"key":"foo","value":"bar"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "Ok") {
			t.Fatalf("unexpected body %s", rec.Body.String())
		}
		var v string
		if err := db.QueryRow("SELECT value FROM kv WHERE key = 'foo'").Scan(&v); err != nil || v != "bar" {
			t.Fatalf("row not stored: %v %q", err, v)
		}
	})
}
