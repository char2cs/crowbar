package live_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/handover"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/live"
)

func TestNativeView_HandingOverAThreadWithNoRunnerStartsNothing(t *testing.T) {
	running := live.NewLive(untouched{})
	view := live.NewNativeView(running, handover.New(running.Conns, running.Attached, running.Table, nil), nil, nil, nil, nil, nil, nil, nil, nil, untouched{})

	require.NoError(t, view.Show(t.Context(), "t1"))
}
