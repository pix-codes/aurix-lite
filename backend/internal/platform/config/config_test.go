package config

import "testing"

func TestLoad(t *testing.T) {
	keys := []string{"HTTP_ADDR", "DATABASE_URL", "AUDIT_DATABASE_URL", "REDIS_URL", "OPENSEARCH_URL", "JWT_SECRET", "TLS_CERT_FILE", "TLS_KEY_FILE", "LOG_LEVEL"}

	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults",
			want: Config{
				HTTPAddr:         ":8443",
				DatabaseURL:      "postgres://aurix:change_me@localhost:54322/aurix_core?sslmode=disable",
				AuditDatabaseURL: "postgres://aurix:change_me@localhost:54322/aurix_audit?sslmode=disable",
				RedisURL:         "redis://localhost:6379/0",
				OpenSearchURL:    "http://localhost:9200",
				JWTSecret:        "",
				TLSCertFile:      "infrastructure/tls/local.crt",
				TLSKeyFile:       "infrastructure/tls/local.key",
				LogLevel:         "info",
			},
		},
		{
			name: "environment overrides",
			env: map[string]string{
				"HTTP_ADDR":          ":9443",
				"DATABASE_URL":       "postgres://user:pass@db:5432/other?sslmode=disable",
				"AUDIT_DATABASE_URL": "postgres://user:pass@auditdb:5432/audit?sslmode=disable",
				"REDIS_URL":          "redis://cache:6380/1",
				"OPENSEARCH_URL":     "http://search:9201",
				"JWT_SECRET":         "a-test-secret-that-is-at-least-32-bytes",
				"TLS_CERT_FILE":      "/etc/aurix/tls/core.crt",
				"TLS_KEY_FILE":       "/etc/aurix/tls/core.key",
				"LOG_LEVEL":          "DEBUG",
			},
			want: Config{
				HTTPAddr:         ":9443",
				DatabaseURL:      "postgres://user:pass@db:5432/other?sslmode=disable",
				AuditDatabaseURL: "postgres://user:pass@auditdb:5432/audit?sslmode=disable",
				RedisURL:         "redis://cache:6380/1",
				OpenSearchURL:    "http://search:9201",
				JWTSecret:        "a-test-secret-that-is-at-least-32-bytes",
				TLSCertFile:      "/etc/aurix/tls/core.crt",
				TLSKeyFile:       "/etc/aurix/tls/core.key",
				LogLevel:         "debug",
			},
		},
		{
			name:    "invalid log level",
			env:     map[string]string{"LOG_LEVEL": "verbose"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range keys {
				t.Setenv(key, "")
			}
			for key, value := range tt.env {
				t.Setenv(key, value)
			}

			got, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
