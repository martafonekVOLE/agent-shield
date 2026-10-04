package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

const (
	auditStateDir = ".local/state/shield"
	auditLogFile  = "audit.jsonl"
)

func NewFileAuditLogger() *slog.Logger {
	home, err := os.UserHomeDir()
	if err != nil {
		return slog.New(slog.NewJSONHandler(io.Discard, nil))
	}

	dir := filepath.Join(home, auditStateDir)
	err = os.MkdirAll(dir, 0o755)
	if err != nil {
		return slog.New(slog.NewJSONHandler(io.Discard, nil))
	}

	f, err := os.OpenFile(filepath.Join(dir, auditLogFile), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return slog.New(slog.NewJSONHandler(io.Discard, nil))
	}
	return slog.New(slog.NewJSONHandler(f, nil))
}
