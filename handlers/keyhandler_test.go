package handlers

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo"
)

func TestSetKeyEmptyKey(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, body := range []string{`{"key":"","value":"x"}`, `{"value":"x"}`} {
		e := echo.New()
		req := httptest.NewRequest(http.MethodPost, "/kv/set", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		if err := SetKey(nil, logger)(c); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "key must not be empty") {
			t.Fatalf("unexpected body %s", rec.Body.String())
		}
	}
}
