package database

import (
	"io"
	"log/slog"
	"testing"
)

func TestDbSetKeyEmptyKey(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := DbSetKey(logger, nil, "", "x", 0); err != ErrEmptyKey {
		t.Fatalf("expected ErrEmptyKey, got %v", err)
	}
}
