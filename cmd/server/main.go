package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"walking-with-friends/internal/leaderboard"
	"walking-with-friends/internal/server"
	"walking-with-friends/internal/shared/logging"
	"walking-with-friends/internal/storage/memory"
	"walking-with-friends/internal/storage/postgres"
)

func main() {
	cfg := server.ConfigFromEnv()
	logger := logging.New(cfg)
	if err := run(cfg, logger); err != nil {
		logger.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(cfg server.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var store leaderboard.Store = memory.New()
	if url := cfg.DatabaseURL(); url != "" {
		pg, err := postgres.Open(ctx, url)
		if err != nil {
			return err
		}
		defer pg.Close()
		store = pg
		logger.Info("using postgress storage")
	} else {
		logger.Info("using memory storage")
	}

	scores := leaderboard.NewService(store, logger)
	s, err := server.Listen(cfg, logger, scores)
	if err != nil {
		return err
	}

	// Stop the service after the server, so the last points are saved
	scoresCtx, stopScores := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		scores.Run(scoresCtx)
	}()
	defer func() {
		stopScores()
		<-done
	}()

	go func() {
		<-ctx.Done()
		s.Close()
	}()
	return s.Run()
}
