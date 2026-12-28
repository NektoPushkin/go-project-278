package config

import (
	"errors"
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port               string
	Sentry_DSN         string
	DBConfig           string
	Url                string
	DBMaxOpenConns     int
	DBMaxIdleConns     int
	DBConnMaxLifetime  int
	DBConnMaxIdleTime  int
	CorsAllowedOrigins string
	TrustedProxies     string
	TrustedPlatform    string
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
		Port:               getEnv("BACKEND_PORT", "8080"),
		Url:                getEnv("URL", "http://localhost:8080"),
		DBConfig:           getEnv("DATABASE_URL", ""),
		Sentry_DSN:         getEnv("SENTRY_DSN", ""),
		DBMaxOpenConns:     getEnvInt("DB_MAX_OPEN_CONNS", 10),
		DBMaxIdleConns:     getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime:  getEnvInt("DB_CONN_MAX_LIFETIME", 30),
		DBConnMaxIdleTime:  getEnvInt("DB_CONN_MAX_IDLETIME", 5),
		CorsAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", ""),
		TrustedProxies:     getEnv("TRUSTED_PROXIES", "127.0.0.1"),
		// "CF" = gin.PlatformCloudflare: брать реальный IP клиента из CF-Connecting-IP.
		TrustedPlatform: getEnv("TRUSTED_PLATFORM", "CF"),
	}

	if cfg.Url == "" {
		return nil, errors.New("server url must not be empty")
	}
	return cfg, nil
}

func (c *Config) CORSOrigins() []string {
	return splitList(c.CorsAllowedOrigins)
}

func (c *Config) TrustedProxyList() []string {
	return splitList(c.TrustedProxies)
}

func splitList(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func getEnv(code, def string) string {
	if v := os.Getenv(code); v != "" {
		return v
	}
	return def
}

func getEnvInt(code string, def int) int {
	if v := os.Getenv(code); v != "" {
		if v, err := strconv.Atoi(v); err == nil {
			return v
		} else {
			log.Println("error parsing config to int", code)
			return def
		}
	}
	return def
}
