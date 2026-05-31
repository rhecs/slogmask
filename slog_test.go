package slogmask

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestSlogHandler(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewHandler(slog.NewJSONHandler(&buf, nil)))

	logger.Info(
		"user login",
		"phone", "13800138000",
		"password", "secret",
		slog.Group("account", "email", "alice@example.com"),
	)

	got := buf.String()
	for _, leaked := range []string{"13800138000", "secret", "alice@example.com"} {
		if strings.Contains(got, leaked) {
			t.Fatalf("expected %q to be redacted from %s", leaked, got)
		}
	}
	if !strings.Contains(got, "138****8000") {
		t.Fatalf("expected phone to be partially redacted, got %s", got)
	}
}
