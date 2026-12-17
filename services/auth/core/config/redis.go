package config

import (
	"fmt"
	"net"
	"strconv"

	"github.com/kelseyhightower/envconfig"
)

type RedisConfig struct {
	Host     string `envconfig:"HOST" default:"localhost"`
	Port     int    `envconfig:"PORT" required:"true"`
	Password string `envconfig:"PASSWORD"`
	DB       int    `envconfig:"DB" default:"0"`
}

func (c RedisConfig) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

func NewRedisConfig() (RedisConfig, error) {
	const op = "config.NewRedisConfig"

	var cfg RedisConfig
	if err := envconfig.Process("REDIS", &cfg); err != nil {
		return RedisConfig{}, fmt.Errorf("%s: process config: %w", op, err)
	}

	if cfg.Port < 1 || cfg.Port > 65535 {
		return RedisConfig{}, fmt.Errorf("%s: REDIS_PORT must be between 1 and 65535", op)
	}
	if cfg.DB < 0 {
		return RedisConfig{}, fmt.Errorf("%s: REDIS_DB must not be negative", op)
	}

	return cfg, nil
}

func NewRedisConfigMust() RedisConfig {
	cfg, err := NewRedisConfig()
	if err != nil {
		panic(fmt.Errorf("load Redis config: %w", err))
	}
	return cfg
}
