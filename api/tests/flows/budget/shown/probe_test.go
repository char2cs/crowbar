package shown

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

func TestProbeNeverPassesWithoutAMeasurement(t *testing.T) {
	missing := limit.Config{Binary: daemon.Binary{Path: filepath.Join(t.TempDir(), "missing")}}
	probe := NewProbe(missing, t.TempDir(), nil)
	require.Equal(t, []limit.Row{limit.ChatShown()}, probe.Rows())
	verdicts, err := probe.Measure(context.Background())
	require.Error(t, err)
	require.Len(t, verdicts, 1)
	require.Error(t, verdicts[0].Err())
}
