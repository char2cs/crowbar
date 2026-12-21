package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestHookParser_ARawEventThatIsNotJSONIsRefused(t *testing.T) {
	w := newWorld(t)
	got, err := agent.NewHookAgents(w.agent).HookAgent(t.Context(), model.Runner{ProviderID: claude})
	require.NoError(t, err)

	_, err = got.Parser.ParseHook("session_start", []byte("not json"), model.ChannelAPI)

	require.Error(t, err)
}
