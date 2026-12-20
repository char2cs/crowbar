package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPromptSpawner_SpawningForAThreadThatDoesNotExistFails(t *testing.T) {
	w := newWorld(t)

	_, err := agent.NewPromptSpawner(w.agent).Spawn(t.Context(), "gone", claude, delivery.SpawnInput{})

	require.Error(t, err)
}
