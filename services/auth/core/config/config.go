package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	TimeZone *time.Location
}

func NewConfig() (*Config, error) {
	const op = "config.NewConfig"

	timeZone := os.Getenv("TIME_ZONE")
	if timeZone == "" {
		timeZone = "UTC"
	}

	location, err := time.LoadLocation(timeZone)
	if err != nil {
		return nil, fmt.Errorf("%s: load time zone %q: %w", op, timeZone, err)
	}

	return &Config{TimeZone: location}, nil
}

func NewConfigMust() *Config {
	cfg, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("load global config: %w", err))
	}
	return cfg
}
