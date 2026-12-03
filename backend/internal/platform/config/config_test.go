package config

import "testing"

func TestLoad(t *testing.T) {
	keys := []string{"HTTP_ADDR", "TLS_CERT_FILE", "TLS_KEY_FILE", "LOG_LEVEL"}

	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults",
			want: Config{":8443", "infrastructure/tls/local.crt", "infrastructure/tls/local.key", "info"},
		},
		{
			name: "environment overrides",
			env: map[string]string{
				"HTTP_ADDR":     ":9443",
				"TLS_CERT_FILE": "/etc/aurix/tls/core.crt",
				"TLS_KEY_FILE":  "/etc/aurix/tls/core.key",
				"LOG_LEVEL":     "DEBUG",
			},
			want: Config{":9443", "/etc/aurix/tls/core.crt", "/etc/aurix/tls/core.key", "debug"},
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
