package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/alexedwards/scs/pgxstore"
	"golang.org/x/sync/errgroup"

	"go-demo/internal/config"
	"go-demo/internal/httpx"
	"go-demo/internal/postgres"
	"go-demo/internal/userapi"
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

	cfg, err := config.Load[config.UserAPI]()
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

	sessionStore := pgxstore.New(pool)
	defer sessionStore.StopCleanup()

	db := postgres.NewDB(pool)
	reviews := postgres.NewReviewRepository(db)

	router := userapi.NewRouter(userapi.Deps{
		Products:       userapi.NewProductService(db, postgres.NewProductRepository(db), reviews),
		Auth:           userapi.NewAuthService(postgres.NewUserRepository(db)),
		Sessions:       userapi.NewSessionManager(sessionStore, cfg.SessionIdleTimeout, cfg.SessionCookieSecure),
		DB:             pool,
		InternalAPIURL: cfg.InternalAPIURL,
	})
	sender := userapi.NewReviewSender(db, reviews, userapi.StubReviewClient{}, cfg.ReviewSendInterval)

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		return httpx.Serve(ctx, cfg.HTTP, router)
	})
	group.Go(func() error {
		sender.Run(ctx)
		return nil
	})

	return group.Wait()
}
