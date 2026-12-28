package config

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
)

type Database struct {
	URL         string        `env:"DATABASE_URL,required,notEmpty"`
	LockTimeout time.Duration `env:"DATABASE_LOCK_TIMEOUT" envDefault:"30s"`
}

type HTTP struct {
	Addr            string        `env:"HTTP_ADDR" envDefault:":8080"`
	ShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"15s"`
}

type Log struct {
	Level slog.Level `env:"LOG_LEVEL" envDefault:"INFO"`
}

type UserAPI struct {
	Database Database
	HTTP     HTTP
	Log      Log

	SessionIdleTimeout  time.Duration `env:"SESSION_IDLE_TIMEOUT" envDefault:"30m"`
	SessionCookieSecure bool          `env:"SESSION_COOKIE_SECURE" envDefault:"true"`

	ReviewSendInterval time.Duration `env:"REVIEW_SEND_INTERVAL" envDefault:"4s"`

	InternalAPIURL string `env:"INTERNAL_API_URL" envDefault:"http://127.0.0.1:8090"`
}

type InternalAPI struct {
	Database Database
	HTTP     HTTP
	Log      Log

	APIKey string `env:"INTERNAL_API_KEY,required,notEmpty"`
}

type Migrate struct {
	Database Database
	Log      Log
}

func Load[T any]() (T, error) {
	cfg, err := env.ParseAs[T]()
	if err != nil {
		return cfg, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
