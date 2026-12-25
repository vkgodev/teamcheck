package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/vkgodev/teamcheck/internal/config"
	"github.com/vkgodev/teamcheck/internal/database/postgres"
	"github.com/vkgodev/teamcheck/internal/logger"
	"github.com/vkgodev/teamcheck/internal/migrations"
)

func main() {
	var (
		cmd   = flag.String("cmd", "up", "migration command: up, down, status, version")
		steps = flag.Int("steps", 1, "number of steps for down command")
	)
	flag.Parse()

	cfg, err := config.New()
	if err != nil {
		log.Printf("error loading config: %v", err)
		os.Exit(1)
	}

	appLogger, err := logger.New(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		log.Printf("error initializing logger: %v", err)
		os.Exit(1)
	}
	slog.SetDefault(appLogger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.Postgres)
	if err != nil {
		appLogger.Error("error initializing database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := runMigrations(ctx, pool, *cmd, *steps); err != nil {
		appLogger.Error("migration failed", "cmd", *cmd, "err", err)
		os.Exit(1)
	}

	appLogger.Info("migrations completed", "cmd", *cmd)
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool, cmd string, steps int) error {
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect(string(goose.DialectPostgres)); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}

	switch cmd {
	case "up":
		return goose.UpContext(ctx, db, migrations.Dir)
	case "down":
		if steps < 1 {
			return errors.New("steps must be >= 1")
		}
		for range steps {
			if err := goose.DownContext(ctx, db, migrations.Dir); err != nil {
				return err
			}
		}
		return nil
	case "status":
		return goose.StatusContext(ctx, db, migrations.Dir)
	case "version":
		err := goose.VersionContext(ctx, db, migrations.Dir)
		return err
	default:
		return fmt.Errorf("unknown migration command: %s", cmd)
	}
}
