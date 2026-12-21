package report_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"

	"github.com/stretchr/testify/require"
)

func TestSlogReporterLogsTheError(t *testing.T) {
	var out bytes.Buffer
	reporter := report.NewSlog(slog.New(slog.NewTextHandler(&out, nil)))

	reporter.Report(context.Background(), errors.New("close failed"))

	require.Contains(t, out.String(), "level=ERROR")
	require.Contains(t, out.String(), "close failed")
}
