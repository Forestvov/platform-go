package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Forestvov/platform-go/services/auth/core/config"
	"github.com/Forestvov/platform-go/services/auth/internal/httpapi"
	"github.com/Forestvov/platform-go/services/auth/internal/httpserver"
	"github.com/Forestvov/platform-go/services/auth/internal/ratelimit"
	"github.com/Forestvov/platform-go/services/auth/internal/repository"
	"github.com/Forestvov/platform-go/services/auth/internal/security"
	"github.com/Forestvov/platform-go/services/auth/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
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

	redisConfig := config.NewRedisConfigMust()

	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisConfig.Addr(),
		Password: redisConfig.Password,
		DB:       redisConfig.DB,
	})
	defer redisClient.Close()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("%s: connect to Redis: %w", op, err)
	}

	loginRateLimitConfig := config.NewLoginRateLimitConfigMust()
	loginLimiter, err := ratelimit.NewRedisLoginLimiter(
		redisClient,
		loginRateLimitConfig.MaxRequests,
		loginRateLimitConfig.Window,
	)
	if err != nil {
		return fmt.Errorf("%s: initialize login rate limiter: %w", op, err)
	}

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
	handler := httpapi.NewHandler(auth, tokenSigner)

	httpConfig := httpserver.NewConfigMust()
	httpServer := httpserver.NewHTTPServer(
		httpConfig,
	)

	apiVersionRouter := httpserver.NewAPIVersionRouter(
		httpserver.APIVersionV1,
	)
	apiVersionRouter.RegisterRoutes(handler.APIRoutes(
		httpapi.LoginRateLimit(loginLimiter, loginRateLimitConfig.Window),
	)...)

	httpServer.RegisterRoutes(handler.PublicRoutes()...)
	httpServer.RegisterAPIRoutes(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		return fmt.Errorf("%s: start HTTP server: %w", op, err)
	}

	return nil
}
