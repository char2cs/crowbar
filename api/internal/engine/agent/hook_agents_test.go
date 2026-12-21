package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestHookAgents_AssemblesTheProvidersHookParts(t *testing.T) {
	w := newWorld(t)
	hooks := agent.NewHookAgents(w.agent)

	_, err := hooks.HookAgent(t.Context(), model.Runner{ProviderID: claude})
	_, unknownErr := hooks.HookAgent(t.Context(), model.Runner{ProviderID: "no-such-provider"})

	require.NoError(t, err)
	require.Error(t, unknownErr)
}
