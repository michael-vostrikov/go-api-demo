package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"go-demo/internal/config"
	"go-demo/internal/httpx"
	"go-demo/internal/internalapi"
	"go-demo/internal/postgres"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load[config.InternalAPI]()
	if err != nil {
		return err
	}
	if len(args) > 0 && args[0] == "healthcheck" {
		return httpx.Healthcheck(ctx, cfg.HTTP)
	}
	config.SetupLogger(cfg.Log)

	pool, err := postgres.NewPool(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	db := postgres.NewDB(pool)
	reviews := internalapi.NewReviewService(db, postgres.NewProductRepository(db), postgres.NewReviewRepository(db))

	return httpx.Serve(ctx, cfg.HTTP, internalapi.NewRouter(reviews, pool, cfg.APIKey))
}
