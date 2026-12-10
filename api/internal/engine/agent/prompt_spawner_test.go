package agent_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestPromptSpawner_SpawningForAThreadThatDoesNotExistFails(t *testing.T) {
	w := newWorld(t)

	_, err := agent.NewPromptSpawner(w.agent).Spawn(t.Context(), "gone", claude, prompt.SpawnInput{})

	require.Error(t, err)
}
