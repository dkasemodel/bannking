package config_test

import (
	"strings"
	"testing"

	"github.com/dkasemodel/account/src/infra/shared/config"
)

var envNames = []string{"DEBUG", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSL", "DB_TIME_ZONE"}

// resetConfig clears the environment variables this package reads and
// restores the package defaults, so every test starts from the same state.
func resetConfig(t *testing.T) {
	t.Helper()
	for _, name := range envNames {
		t.Setenv(name, "")
	}
	config.DEBUG = false
	config.DB_HOST = "localhost"
	config.DB_PORT = 5432
	config.DB_USER = "postgres"
	config.DB_PASSWORD = ""
	config.DB_NAME = ""
	config.DB_SSL = false
	config.DB_TIME_ZONE = "America/Sao_Paulo"
}

func TestLoadDefaults(t *testing.T) {
	resetConfig(t)

	if err := config.Load(); err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}
	if config.DEBUG || config.DB_HOST != "localhost" || config.DB_PORT != 5432 || config.DB_USER != "postgres" ||
		config.DB_PASSWORD != "" || config.DB_NAME != "" || config.DB_SSL || config.DB_TIME_ZONE != "America/Sao_Paulo" {
		t.Errorf("defaults changed: config.DEBUG=%v HOST=%q PORT=%d USER=%q PASSWORD=%q NAME=%q SSL=%v TZ=%q",
			config.DEBUG, config.DB_HOST, config.DB_PORT, config.DB_USER, config.DB_PASSWORD, config.DB_NAME, config.DB_SSL, config.DB_TIME_ZONE)
	}
}

func TestLoadFromEnv(t *testing.T) {
	resetConfig(t)
	t.Setenv("DEBUG", "true")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "6543")
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "banking")
	t.Setenv("DB_SSL", "true")
	t.Setenv("DB_TIME_ZONE", "UTC")

	if err := config.Load(); err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}
	if !config.DEBUG || config.DB_HOST != "db.internal" || config.DB_PORT != 6543 || config.DB_USER != "app" ||
		config.DB_PASSWORD != "secret" || config.DB_NAME != "banking" || !config.DB_SSL || config.DB_TIME_ZONE != "UTC" {
		t.Errorf("env not loaded: config.DEBUG=%v HOST=%q PORT=%d USER=%q PASSWORD=%q NAME=%q SSL=%v TZ=%q",
			config.DEBUG, config.DB_HOST, config.DB_PORT, config.DB_USER, config.DB_PASSWORD, config.DB_NAME, config.DB_SSL, config.DB_TIME_ZONE)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		value   string
		wantErr string
	}{
		{"debug", "DEBUG", "maybe", `invalid DEBUG value "maybe"`},
		{"port", "DB_PORT", "abc", "could not parse DB_PORT, permited int value, got abc"},
		{"ssl", "DB_SSL", "sometimes", "could not parse DB_SSL, permited bool value, got sometimes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetConfig(t)
			t.Setenv(tt.env, tt.value)

			err := config.Load()
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("config.Load() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
