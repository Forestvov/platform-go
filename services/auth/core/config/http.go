package config

import (
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type HTTPConfig struct {
	Port              int           `envconfig:"PORT" required:"true"`
	ShutdownTimeout   time.Duration `envconfig:"SHUTDOWN_TIMEOUT" default:"30s"`
	ReadHeaderTimeout time.Duration `envconfig:"READ_HEADER_TIMEOUT" default:"5s"`
	ReadTimeout       time.Duration `envconfig:"READ_TIMEOUT" default:"15s"`
	WriteTimeout      time.Duration `envconfig:"WRITE_TIMEOUT" default:"30s"`
	IdleTimeout       time.Duration `envconfig:"IDLE_TIMEOUT" default:"60s"`
}

func (c HTTPConfig) Addr() string {
	return net.JoinHostPort("", strconv.Itoa(c.Port))
}

func NewHTTPConfig() (HTTPConfig, error) {
	const op = "config.NewHTTPConfig"

	var cfg HTTPConfig
	if err := envconfig.Process("AUTH_HTTP", &cfg); err != nil {
		return HTTPConfig{}, fmt.Errorf("%s: process config: %w", op, err)
	}
	return cfg, nil
}

func NewHTTPConfigMust() HTTPConfig {
	cfg, err := NewHTTPConfig()
	if err != nil {
		panic(fmt.Errorf("load HTTP config: %w", err))
	}
	return cfg
}
