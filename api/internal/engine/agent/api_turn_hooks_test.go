package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestAPITurnHooks_AHookOfAnUnknownRunnerIsRefused(t *testing.T) {
	w := newWorld(t)
	hooks := agent.NewAPITurnHooks(w.agent)

	reply, ask, err := hooks.Hook(t.Context(), "no-runner", claude, "Stop", []byte(`{}`))

	require.Error(t, err)
	assert.Empty(t, reply)
	assert.Empty(t, ask)
}
