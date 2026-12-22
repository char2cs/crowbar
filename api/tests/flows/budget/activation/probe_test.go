package activation

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

func brokenConfig(
	t *testing.T,
) limit.Config {
	t.Helper()
	return limit.Config{Binary: daemon.Binary{Path: filepath.Join(t.TempDir(), "missing")}}
}

func TestProbeCannotPassWithoutAnEngine(t *testing.T) {
	probe := NewProbe(brokenConfig(t), t.TempDir())
	verdicts, err := probe.Measure(context.Background())
	require.Error(t, err)
	require.Len(t, verdicts, len(probe.Rows()))
	for _, verdict := range verdicts {
		require.Error(t, verdict.Err(), verdict.Row.Name)
	}
}
