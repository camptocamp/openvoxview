package config

import (
	"log/slog"
	"testing"
)

func TestGetPuppetDbAddress(t *testing.T) {
	tests := []struct {
		name string
		host string
		port uint64
		tls  bool
		want string
	}{
		{name: "plain http", host: "puppetdb", port: 8080, tls: false, want: "http://puppetdb:8080"},
		{name: "tls", host: "puppetdb.example.com", port: 8081, tls: true, want: "https://puppetdb.example.com:8081"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cfg Config
			cfg.PuppetDB.Host = tt.host
			cfg.PuppetDB.Port = tt.port
			cfg.PuppetDB.TLS = tt.tls

			if got := cfg.GetPuppetDbAddress(); got != tt.want {
				t.Errorf("GetPuppetDbAddress() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetLogLevel(t *testing.T) {
	tests := []struct {
		level LogLevel
		want  slog.Level
	}{
		{level: LOG_LEVEL_DEBUG, want: slog.LevelDebug},
		{level: LOG_LEVEL_INFO, want: slog.LevelInfo},
		{level: LOG_LEVEL_WARN, want: slog.LevelWarn},
		{level: LOG_LEVEL_ERROR, want: slog.LevelError},
		{level: "", want: slog.LevelInfo},
		{level: "unknown", want: slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(string(tt.level), func(t *testing.T) {
			cfg := Config{LogLevel: tt.level}

			if got := cfg.GetLogLevel(); got != tt.want {
				t.Errorf("GetLogLevel() = %v, want %v", got, tt.want)
			}
		})
	}
}
