package logging

import (
	"log/slog"
	"os"

	"walking-with-friends/internal/shared/config"
)

func New(cfg config.Config) *slog.Logger {
	level := slog.LevelInfo
	if cfg.Debug() {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}
