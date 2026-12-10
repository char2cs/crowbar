package agent_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestThreadStopper_StopsTheThreadThroughTheStopStage(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	require.NoError(t, agent.NewThreadStopper(w.agent).Stop(t.Context(), "t1"))
}
