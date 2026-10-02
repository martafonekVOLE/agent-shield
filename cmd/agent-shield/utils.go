package main

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

func argParse(args []string) (func() error, error) {
	if len(args) == 0 {
		return func() error { usage(); return nil }, nil
	}

	switch args[0] {
	case ArgRun:
		return func() error {
			return run(args[1:])
		}, nil
	case ArgLog:
		return nil, errors.New(ErrNotImplemented)
	default:
		return nil, errors.New(ErrUnknownArgument)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  agent-shield run [--profile X] [--] <command> [args...]
  agent-shield log`)
}

func newFileAuditLogger() *slog.Logger {
	home, err := os.UserHomeDir()
	if err != nil {
		return slog.New(slog.NewJSONHandler(io.Discard, nil))
	}
	dir := filepath.Join(home, ".local", "state", "shield")
	err = os.MkdirAll(dir, 0o755)
	if err != nil {
		return slog.New(slog.NewJSONHandler(io.Discard, nil))
	}
	f, err := os.OpenFile(filepath.Join(dir, "audit.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return slog.New(slog.NewJSONHandler(io.Discard, nil))
	}
	return slog.New(slog.NewJSONHandler(f, nil))
}
