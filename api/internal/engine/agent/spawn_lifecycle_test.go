package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
)

func TestSpawnLifecycle_SpawningForAThreadThatDoesNotExistFails(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Spawner.Spawn(t.Context(), "gone", claude, agent.SpawnInput(launch.SpawnInput{}))

	require.Error(t, err)
	assert.Empty(t, w.terminal.created)
}
