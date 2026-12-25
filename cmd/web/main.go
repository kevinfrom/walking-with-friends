package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"walking-with-friends/internal/leaderboard"
	"walking-with-friends/internal/shared/logging"
	"walking-with-friends/internal/storage/postgres"
	"walking-with-friends/internal/web"
)

func main() {
	cfg := web.ConfigFromEnv()
	logger := logging.New(cfg)
	if err := run(cfg, logger); err != nil {
		logger.Error("web server stopped", "err", err)
		os.Exit(1)
	}
}

func run(cfg web.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.DatabaseURL() == "" {
		return errors.New("DATABASE_URL is required")
	}
	store, err := postgres.Open(ctx, cfg.DatabaseURL())
	if err != nil {
		return err
	}
	defer store.Close()

	s := web.New(leaderboard.NewService(store, logger), logger)
	go s.Run(ctx, store.Watch)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port()),
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		srv.Close() // also ends open event streams
	}()

	logger.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
