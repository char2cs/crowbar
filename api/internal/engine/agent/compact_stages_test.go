package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCompactStages_CompactingAThreadThatDoesNotExistFails(t *testing.T) {
	w := newWorld(t)

	err := agent.StagesOf(w.agent).Compact.Compact(t.Context(), "gone")

	require.Error(t, err)
}

func TestCompactStages_StoppingAShellThatIsNotRunningIsRefused(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	err := agent.StagesOf(w.agent).Shellstop.Stop(t.Context(), "t1", "sh-1")

	require.ErrorIs(t, err, problem.ErrConflict)
}
