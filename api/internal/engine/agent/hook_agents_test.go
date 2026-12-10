package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestHookAgents_AssemblesTheProvidersHookParts(t *testing.T) {
	w := newWorld(t)
	hooks := agent.NewHookAgents(w.agent)

	got, err := hooks.HookAgent(t.Context(), model.Runner{ProviderID: claude})
	_, unknownErr := hooks.HookAgent(t.Context(), model.Runner{ProviderID: "no-such-provider"})

	require.NoError(t, err)
	assert.NotNil(t, got.Parser)
	assert.NotNil(t, got.Telemetry)
	assert.NotNil(t, got.Answers)
	assert.NotNil(t, got.Prompts)
	assert.NotNil(t, got.Turns)
	assert.NotNil(t, got.Routing)
	require.Error(t, unknownErr)
}
