package logs

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStdLoggerWriteStripsTrailingNewline(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	sl := NewStdLogger(logger)

	n, err := sl.Write([]byte("hello world\n"))
	require.NoError(t, err)
	require.Equal(t, 12, n)
	require.Contains(t, buf.String(), "hello world")
	require.NotContains(t, buf.String(), "hello world\n")
}

func TestStdLoggerPrintfAndFatalf(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	sl := NewStdLogger(logger)

	sl.Printf("info %s", "msg")
	require.Contains(t, buf.String(), "info msg")

	buf.Reset()
	sl.Fatalf("fatal %d", 1)
	require.Contains(t, buf.String(), "fatal 1")
}
