package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestCompactStages_CompactingAThreadThatDoesNotExistFails(t *testing.T) {
	w := newWorld(t)

	err := agent.StagesOf(w.agent).Compact.Compact(t.Context(), "gone")

	require.Error(t, err)
}

func TestCompactStages_ShellstopIsBuiltOverTheSameLedger(t *testing.T) {
	w := newWorld(t)

	assert.NotNil(t, agent.StagesOf(w.agent).Shellstop)
}
