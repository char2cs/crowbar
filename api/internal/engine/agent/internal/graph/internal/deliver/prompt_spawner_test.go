package deliver_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/deliver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnrun"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
)

type noThread struct {
	spawnrun.Runner
}

func (noThread) Spawn(
	context.Context,
	string,
	string,
	step.Input,
) (
	string,
	error,
) {
	return "", problem.ErrNotFound
}

func TestPromptSpawner_SpawningForAThreadThatDoesNotExistFails(t *testing.T) {
	_, err := deliver.NewPromptSpawner(noThread{}).Spawn(t.Context(), "gone", "claude", delivery.SpawnInput{})

	require.ErrorIs(t, err, problem.ErrNotFound)
}
