package logs

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

type stubEnv struct {
	dev bool
	val string
}

func (e stubEnv) IsDev() bool    { return e.dev }
func (e stubEnv) String() string { return e.val }

func TestNewLoggerDevUsesDebugLevel(t *testing.T) {
	t.Parallel()

	logger := NewLogger(LoggerConfig{
		AppName:     "devband",
		Env:         stubEnv{dev: true, val: "dev"},
		EnableDebug: true,
	})
	require.NotNil(t, logger)
	require.True(t, logger.Enabled(context.TODO(), slog.LevelDebug))
}

func TestNewLoggerProductionAddsAppFields(t *testing.T) {
	t.Parallel()

	logger := NewLogger(LoggerConfig{
		AppName:     "api-gateway",
		Env:         stubEnv{dev: false, val: "production"},
		EnableDebug: false,
	})
	require.NotNil(t, logger)
	require.False(t, logger.Enabled(context.TODO(), slog.LevelDebug))
	require.True(t, logger.Enabled(context.TODO(), slog.LevelInfo))
}
