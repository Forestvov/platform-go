package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"

	"github.com/kelseyhightower/envconfig"
)

type PostgresConfig struct {
	Host     string `envconfig:"HOST" required:"true"`
	Port     int    `envconfig:"PORT" required:"true"`
	Database string `envconfig:"DB" required:"true"`
	User     string `envconfig:"USER" required:"true"`
	Password string `envconfig:"PASSWORD" required:"true"`
}

func (c PostgresConfig) DSN() string {
	query := url.Values{}
	query.Set("sslmode", "disable")

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Path:     "/" + c.Database,
		RawQuery: query.Encode(),
	}
	return dsn.String()
}

func NewPostgresConfig() (PostgresConfig, error) {
	const op = "config.NewPostgresConfig"

	var cfg PostgresConfig
	if err := envconfig.Process("POSTGRES_AUTH", &cfg); err != nil {
		return PostgresConfig{}, fmt.Errorf("%s: process config: %w", op, err)
	}
	return cfg, nil
}

func NewPostgresConfigMust() PostgresConfig {
	cfg, err := NewPostgresConfig()
	if err != nil {
		panic(fmt.Errorf("load PostgreSQL config: %w", err))
	}
	return cfg
}
