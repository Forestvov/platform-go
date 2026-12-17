package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type LoginRateLimitConfig struct {
	MaxRequests int           `envconfig:"MAX_REQUESTS" required:"true"`
	Window      time.Duration `envconfig:"WINDOW" required:"true"`
}

func NewLoginRateLimitConfig() (LoginRateLimitConfig, error) {
	const op = "config.NewLoginRateLimitConfig"

	var cfg LoginRateLimitConfig
	if err := envconfig.Process("AUTH_LOGIN_RATE_LIMIT", &cfg); err != nil {
		return LoginRateLimitConfig{}, fmt.Errorf("%s: process config: %w", op, err)
	}

	if cfg.MaxRequests < 1 {
		return LoginRateLimitConfig{}, fmt.Errorf("%s: MAX_REQUESTS must be positive", op)
	}
	if cfg.Window <= 0 {
		return LoginRateLimitConfig{}, fmt.Errorf("%s: WINDOW must be positive", op)
	}

	return cfg, nil
}

func NewLoginRateLimitConfigMust() LoginRateLimitConfig {
	cfg, err := NewLoginRateLimitConfig()
	if err != nil {
		panic(fmt.Errorf("load login rate limit config: %w", err))
	}
	return cfg
}
