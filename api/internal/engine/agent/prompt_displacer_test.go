package agent_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPromptDisplacer_ADormantThreadHasNothingToDisplace(t *testing.T) {
	w := newWorld(t)
	displacer := agent.NewPromptDisplacer(w.agent)

	displacer.MarkDisplaced("t1")

	require.NoError(t, displacer.QuitOutgoing(t.Context(), "t1"))
}
