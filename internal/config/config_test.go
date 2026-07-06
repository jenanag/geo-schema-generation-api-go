package config

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("READ_TIMEOUT", "")
	t.Setenv("WRITE_TIMEOUT", "")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "")

	cfg, err := Load()

	require.NoError(t, err)
	require.Equal(t, "8080", cfg.Port)
	require.Equal(t, slog.LevelInfo, cfg.LogLevel)
	require.Equal(t, "local", cfg.AppEnv)
	require.Equal(t, 10*time.Second, cfg.ReadTimeout)
	require.Equal(t, int64(32768), cfg.MaxRequestBodyBytes)
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("APP_ENV", "test")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("READ_TIMEOUT", "2s")
	t.Setenv("WRITE_TIMEOUT", "3s")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "4s")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "1234")

	cfg, err := Load()

	require.NoError(t, err)
	require.Equal(t, "9090", cfg.Port)
	require.Equal(t, slog.LevelDebug, cfg.LogLevel)
	require.Equal(t, "test", cfg.AppEnv)
	require.Equal(t, 2*time.Second, cfg.ReadTimeout)
	require.Equal(t, 3*time.Second, cfg.WriteTimeout)
	require.Equal(t, 4*time.Second, cfg.ProviderCallTimeout)
	require.Equal(t, int64(1234), cfg.MaxRequestBodyBytes)
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		key   string
		value string
	}{
		{"LOG_LEVEL", "trace"},
		{"READ_TIMEOUT", "bad"},
		{"WRITE_TIMEOUT", "0s"},
		{"PROVIDER_CALL_TIMEOUT", "-1s"},
		{"MAX_REQUEST_BODY_BYTES", "0"},
		{"MAX_REQUEST_BODY_BYTES", "bad"},
	}

	for _, tt := range tests {
		t.Run(tt.key+tt.value, func(t *testing.T) {
			t.Setenv("LOG_LEVEL", "")
			t.Setenv("READ_TIMEOUT", "")
			t.Setenv("WRITE_TIMEOUT", "")
			t.Setenv("PROVIDER_CALL_TIMEOUT", "")
			t.Setenv("MAX_REQUEST_BODY_BYTES", "")
			t.Setenv(tt.key, tt.value)

			_, err := Load()

			require.Error(t, err)
		})
	}
}

func TestParseLogLevelAliases(t *testing.T) {
	level, err := parseLogLevel("warning")
	require.NoError(t, err)
	require.Equal(t, slog.LevelWarn, level)

	level, err = parseLogLevel("error")
	require.NoError(t, err)
	require.Equal(t, slog.LevelError, level)
}
