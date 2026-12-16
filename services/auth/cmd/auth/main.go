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

	core_config "github.com/Forestvov/platform-go/services/auth/core/config"
	core_http_server "github.com/Forestvov/platform-go/services/auth/core/transport/http"
	"github.com/Forestvov/platform-go/services/auth/internal/api"
	"github.com/Forestvov/platform-go/services/auth/internal/service"
	"github.com/Forestvov/platform-go/services/auth/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		slog.Error("auth server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	const op = "main.run"

	cfg := core_config.NewConfigMust()
	time.Local = cfg.TimeZone

	httpConfig := core_http_server.NewConfigMust()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer stop()

	pool, err := pgxpool.New(ctx, httpConfig.Postgres.DSN())
	if err != nil {
		return fmt.Errorf("%s: create PostgreSQL pool: %w", op, err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("%s: connect to PostgreSQL: %w", op, err)
	}

	store := storage.New(pool)
	authServer := service.NewAuth(store)
	handler := api.NewHandler(authServer)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", handler.Register)

	server := http.Server{
		Addr:              httpConfig.HTTP.Addr(),
		Handler:           mux,
		ReadHeaderTimeout: httpConfig.HTTP.ReadHeaderTimeout,
		ReadTimeout:       httpConfig.HTTP.ReadTimeout,
		WriteTimeout:      httpConfig.HTTP.WriteTimeout,
		IdleTimeout:       httpConfig.HTTP.IdleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("%s: serve HTTP: %w", op, err)
		}
		return nil

	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("%s: shut down HTTP server: %w", op, err)
		}
		return nil
	}
}
