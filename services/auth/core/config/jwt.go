package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type JWTConfig struct {
	PrivateKeyPath string        `envconfig:"PRIVATE_KEY_PATH" required:"true"`
	KeyID          string        `envconfig:"KEY_ID" required:"true"`
	Issuer         string        `envconfig:"ISSUER" required:"true"`
	Audience       string        `envconfig:"AUDIENCE" required:"true"`
	AccessTTL      time.Duration `envconfig:"ACCESS_TTL" default:"15m"`
	RefreshTTL     time.Duration `envconfig:"REFRESH_TTL" default:"720h"`
}

func NewJWTConfig() (JWTConfig, error) {
	const op = "config.NewJWTConfig"

	var cfg JWTConfig
	if err := envconfig.Process("JWT", &cfg); err != nil {
		return JWTConfig{}, fmt.Errorf("%s: process config: %w", op, err)
	}
	if cfg.AccessTTL <= 0 {
		return JWTConfig{}, fmt.Errorf("%s: JWT_ACCESS_TTL must be positive", op)
	}
	if cfg.RefreshTTL <= cfg.AccessTTL {
		return JWTConfig{}, fmt.Errorf("%s: JWT_REFRESH_TTL must be greater than JWT_ACCESS_TTL", op)
	}
	return cfg, nil
}

func NewJWTConfigMust() JWTConfig {
	cfg, err := NewJWTConfig()
	if err != nil {
		panic(fmt.Errorf("load JWT config: %w", err))
	}
	return cfg
}
