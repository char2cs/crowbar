package substrate_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/substrate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func claudeHooks(
	t *testing.T,
) (
	agents port.HookAgents,
	hooks port.HookAgent,
) {
	t.Helper()
	agents = substrate.NewHookAgents(lookup.NewDescriptors(descriptor.New(t.TempDir())))
	hooks, err := agents.HookAgent(t.Context(), model.Runner{ProviderID: claude})
	require.NoError(t, err)
	return agents, hooks
}

func TestHookAgents_AssemblesTheProvidersHookParts(t *testing.T) {
	agents, _ := claudeHooks(t)

	_, err := agents.HookAgent(t.Context(), model.Runner{ProviderID: "no-such-provider"})

	require.Error(t, err)
}
