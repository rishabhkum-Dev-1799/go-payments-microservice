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

	"github.com/rishabhkum-Dev-1799/go-payments/internal/platform/config"
	"github.com/rishabhkum-Dev-1799/go-payments/internal/platform/httpx"
	"github.com/rishabhkum-Dev-1799/go-payments/internal/platform/logging"
	"github.com/rishabhkum-Dev-1799/go-payments/internal/platform/postgres"
)

var version = "dev"

func main() {
	// loading the config from the build in load config function ..r
	cfg, err := loadConfig(config.New(os.LookupEnv))
	if err != nil {
		fmt.Fprintln(os.Stderr, "wallet:", err)
		os.Exit(2)
	}
	// Creating the new logger instance ...r
	logger := logging.New(os.Stdout, logging.Options{
		Service: "wallet",
		Version: version,
		Level:   cfg.LogLevel,
		Format:  cfg.LogFormat,
	})
	// Setting the default logger ...r
	slog.SetDefault(logger)
	// Creating the instance of  the new Postgres pool ...r
	pool, err := postgres.NewPool(context.Background(), cfg.DatabaseURL, int32(cfg.DBMaxConns))
	if err != nil {
		logger.Error("connect to postgres %w", err)
		os.Exit(1)
	}
	logger.Info("Connected with postgres with Max connections %d", pool.Config().MaxConns)
	// Intializing the mux http handler
	mux := http.NewServeMux()
	// Using the http server mux as the handler function ...r
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Content-Type", "application/json")
		if err := pool.Ping(ctx); err != nil {
			logger.Error("initialize:unable to ping the database", "err", err)
			httpx.WriteJSON(w, r, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Now creating the server for the server handler ...r
	srv := &http.Server{
		Addr:              ":8081",
		Handler:           httpx.Chain(mux, httpx.RequstID, httpx.AccessLog(logger), httpx.Recover(logger)),
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
	// Now here writing the code for the graceful shutdown for the application and handling ...r
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("wallet service listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server startup failed", "err", err)
			os.Exit(1)
		}
	}()
	// Till here the program will be frezzed till we get the done signal which can be either from program termination or the interupption
	<-ctx.Done()
	logger.Info("shutting down gracefully")
	// Creating the shutdown ctx With Timeout of the 10 second that within the 10 second the server should be stopped else the cancel will be called ...r
	shutDownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutDownCtx); err != nil {
		logger.Error("shutdown failed", "err", err)
	}
	logger.Info("Server Stopped")
}
