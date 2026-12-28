package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"go-demo/internal/config"
	"go-demo/internal/postgres"
	"go-demo/migrations"
)

func main() {
	if err := run(); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load[config.Migrate]()
	if err != nil {
		return err
	}
	config.SetupLogger(cfg.Log)

	pool, err := postgres.NewPool(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	return postgres.Migrate(ctx, pool, migrations.FS)
}
