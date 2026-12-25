package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/vkgodev/teamcheck/internal/config"
	"github.com/vkgodev/teamcheck/internal/database/postgres"
	"github.com/vkgodev/teamcheck/internal/logger"
)

func main() {
	// Config
	cfg, err := config.New()
	if err != nil {
		log.Printf("Error loading config: %v", err)
		os.Exit(1)
	}

	// Logger
	appLogger, err := logger.New(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		log.Printf("Error initializing logger: %v", err)
		os.Exit(1)
	}
	slog.SetDefault(appLogger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Postgres
	pool, err := postgres.NewPool(ctx, cfg.Postgres)
	if err != nil {
		appLogger.Error("Error initializing database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	txManager := postgres.NewTxManager(pool)
	_ = txManager

	appLogger.Info("teamcheck initialized", "http_addr", cfg.HTTP.Addr)

	<-ctx.Done()
	appLogger.Info("shutting down")

}
