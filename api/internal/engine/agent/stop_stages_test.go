package agent_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestStopStages_StoppingAThreadWithNothingLiveSucceeds(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	err := agent.StagesOf(w.agent).Stop.Stop(t.Context(), "t1")

	require.NoError(t, err)
}
