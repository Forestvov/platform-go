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

	"github.com/Forestvov/platform-go/services/auth/core/config"
	"github.com/Forestvov/platform-go/services/auth/internal/repository"
	"github.com/Forestvov/platform-go/services/auth/internal/security"
	"github.com/Forestvov/platform-go/services/auth/internal/service"
	"github.com/Forestvov/platform-go/services/auth/internal/transport"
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

	globalConfig := config.NewConfigMust()
	time.Local = globalConfig.TimeZone

	httpConfig := config.NewHTTPConfigMust()
	postgresConfig := config.NewPostgresConfigMust()
	jwtConfig := config.NewJWTConfigMust()

	tokenSigner, err := security.NewAccessTokenSigner(
		jwtConfig.PrivateKeyPath,
		jwtConfig.KeyID,
		jwtConfig.Issuer,
		jwtConfig.Audience,
		jwtConfig.AccessTTL,
	)
	if err != nil {
		return fmt.Errorf("%s: initialize JWT signer: %w", op, err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, postgresConfig.DSN())
	if err != nil {
		return fmt.Errorf("%s: create PostgreSQL pool: %w", op, err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("%s: connect to PostgreSQL: %w", op, err)
	}

	repo := repository.NewPostgresAuthRepository(pool)
	auth := service.NewAuth(repo, tokenSigner, jwtConfig.RefreshTTL)
	handler := transport.NewHandler(auth)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", handler.Register)
	mux.HandleFunc("POST /auth/login", handler.Login)
	mux.HandleFunc("POST /auth/refresh", handler.Refresh)
	server := http.Server{
		Addr:              httpConfig.Addr(),
		Handler:           mux,
		ReadHeaderTimeout: httpConfig.ReadHeaderTimeout,
		ReadTimeout:       httpConfig.ReadTimeout,
		WriteTimeout:      httpConfig.WriteTimeout,
		IdleTimeout:       httpConfig.IdleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() { serverErrors <- server.ListenAndServe() }()
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("%s: serve HTTP: %w", op, err)
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), httpConfig.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("%s: shut down HTTP server: %w", op, err)
		}
		return nil
	}
}
