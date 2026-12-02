package main

import (
	"log/slog"
	"time"

	"github.com/rishabhkum-Dev-1799/go-payments/internal/platform/config"
	"github.com/rishabhkum-Dev-1799/go-payments/internal/platform/logging"
)

type Config struct {
	Env             string // development or production
	HTTPAddr        string
	ShutdownTimeout time.Duration
	LogLevel        slog.Level
	LogFormat       string
	DatabaseURL     string
	DBMaxConns      int
}

func loadConfig(env *config.Env) (Config, error) {
	c := Config{
		Env:             env.Oneof("APP_ENV", "development", "development", "production"),
		HTTPAddr:        env.String("WALLET_HTTP_ADDR", ":8081"),
		LogLevel:        config.Parse(env, "WALLET_LOG_LEVEL", slog.LevelInfo, logging.ParseLevel),
		ShutdownTimeout: env.Duration("WALLET_SHUTDOWN_TIMEOUT", 10*time.Second),
		DatabaseURL:     env.Required("WALLET_DATABASE_URL"),
		DBMaxConns:      env.Int("WALLET_DB_MAX_CONNS", 10),
	}
	format := "text"
	if c.Env == "production" {
		format = "json"
	}
	c.LogFormat = env.Oneof("WALLET_LOG_FORMAT", format, "text", "json")
	if c.DBMaxConns < 0 || c.DBMaxConns > 100 {
		env.Invalid("WALLET_DB_MAX_CONNS", "max conns should be between 1 to 100")
	}
	return c, env.Err()
}
