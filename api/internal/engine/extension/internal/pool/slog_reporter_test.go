package pool_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

var _ pool.Reporter = (*pool.SlogReporter)(nil)

func TestSlogReporterLogsTheError(t *testing.T) {
	var out bytes.Buffer
	reporter := pool.NewSlogReporter(slog.New(slog.NewTextHandler(&out, nil)))

	reporter.Report(context.Background(), errors.New("close failed"))

	require.Contains(t, out.String(), "level=ERROR")
	require.Contains(t, out.String(), "close failed")
}
