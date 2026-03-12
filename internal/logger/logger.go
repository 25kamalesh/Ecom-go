package logger

import (
	"log/slog"
	"os"
)

// New creates a structured text logger and sets it as the slog default.
func New() *slog.Logger {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)
	return logger
}
