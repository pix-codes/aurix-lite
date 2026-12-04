package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	HTTPAddr         string
	DatabaseURL      string
	AuditDatabaseURL string
	RedisURL         string
	OpenSearchURL    string
	JWTSecret        string
	TLSCertFile      string
	TLSKeyFile       string
	LogLevel         string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:         envOr("HTTP_ADDR", ":8443"),
		DatabaseURL:      envOr("DATABASE_URL", "postgres://aurix:change_me@localhost:54322/aurix_core?sslmode=disable"),
		AuditDatabaseURL: envOr("AUDIT_DATABASE_URL", "postgres://aurix:change_me@localhost:54322/aurix_audit?sslmode=disable"),
		RedisURL:         envOr("REDIS_URL", "redis://localhost:6379/0"),
		OpenSearchURL:    envOr("OPENSEARCH_URL", "http://localhost:9200"),
		JWTSecret:        envOr("JWT_SECRET", ""),
		TLSCertFile:      envOr("TLS_CERT_FILE", "infrastructure/tls/local.crt"),
		TLSKeyFile:       envOr("TLS_KEY_FILE", "infrastructure/tls/local.key"),
		LogLevel:         strings.ToLower(envOr("LOG_LEVEL", "info")),
	}

	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return Config{}, fmt.Errorf("config: invalid LOG_LEVEL %q", cfg.LogLevel)
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
