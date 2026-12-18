package httpserver

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Addr              string        `envconfig:"PORT" required:"true"`
	ShutdownDuration  time.Duration `envconfig:"SHUTDOWN_TIMEOUT" default:"30s"`
	ReadHeaderTimeout time.Duration `envconfig:"READ_HEADER_TIMEOUT" default:"5s"`
	ReadTimeout       time.Duration `envconfig:"READ_TIMEOUT" default:"15s"`
	WriteTimeout      time.Duration `envconfig:"WRITE_TIMEOUT" default:"30s"`
	IdleTimeout       time.Duration `envconfig:"IDLE_TIMEOUT" default:"60s"`
}

func NewConfig() (Config, error) {
	const op = "httpserver.NewConfig"

	var cfg Config
	if err := envconfig.Process("AUTH_HTTP", &cfg); err != nil {
		return Config{}, fmt.Errorf("%s: process config: %w", op, err)
	}
	return cfg, nil
}

func NewConfigMust() Config {
	cfg, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("load HTTP config: %w", err))
	}
	return cfg
}
