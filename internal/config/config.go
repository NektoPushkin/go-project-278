package config

import (
	"errors"
	"os"
)

type Config struct {
	Port       string
	Sentry_DSN string
	DBConfig   string
	Url        string
}

func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(err)
	}
	return cfg
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:       getEnv("BAKCEND_PORT", "8080"),
		Url:        getEnv("URL", "http://localhost:8080"),
		DBConfig:   getEnv("DATABASE_URL", ""),
		Sentry_DSN: getEnv("SENTRY_DSN", ""),
	}

	if cfg.Url == "" {
		return nil, errors.New("server url must not be empty")
	}
	return cfg, nil
}

func getEnv(code, def string) string {
	if v := os.Getenv(code); v != "" {
		return v
	}
	return def
}
