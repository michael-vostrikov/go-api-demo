package config

import (
	"log/slog"
	"os"
)

func SetupLogger(cfg Log) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.Level})))
}
