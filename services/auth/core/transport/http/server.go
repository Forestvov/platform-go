package core_http_server

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	HTTP     HTTP
	Postgres Postgres
}

type HTTP struct {
	Port              int           `envconfig:"PORT" required:"true"`
	ShutdownTimeout   time.Duration `envconfig:"SHUTDOWN_TIMEOUT" default:"30s"`
	ReadHeaderTimeout time.Duration `envconfig:"READ_HEADER_TIMEOUT" default:"5s"`
	ReadTimeout       time.Duration `envconfig:"READ_TIMEOUT" default:"15s"`
	WriteTimeout      time.Duration `envconfig:"WRITE_TIMEOUT" default:"30s"`
	IdleTimeout       time.Duration `envconfig:"IDLE_TIMEOUT" default:"60s"`
}

func (c HTTP) Addr() string {
	return net.JoinHostPort("", strconv.Itoa(c.Port))
}

type Postgres struct {
	Host     string `envconfig:"HOST" required:"true"`
	Port     int    `envconfig:"PORT" required:"true"`
	Database string `envconfig:"DB" required:"true"`
	User     string `envconfig:"USER" required:"true"`
	Password string `envconfig:"PASSWORD" required:"true"`
}

func (c Postgres) DSN() string {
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

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("AUTH_HTTP", &config.HTTP); err != nil {
		return Config{}, fmt.Errorf("process HTTP config: %w", err)
	}

	if err := envconfig.Process("POSTGRES_AUTH", &config.Postgres); err != nil {
		return Config{}, fmt.Errorf("process PostgreSQL config: %w", err)
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err := fmt.Errorf("get HTTP server config: %w", err)
		panic(err)
	}

	return config
}
