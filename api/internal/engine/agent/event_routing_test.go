package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestEventRouting_AnUndeclaredOutboundCallIsNotFound(t *testing.T) {
	w := newWorld(t)
	got, err := agent.NewHookAgents(w.agent).HookAgent(t.Context(), session.Runner{ProviderID: claude})
	require.NoError(t, err)

	_, _, ok := got.Routing.OutboundCall("no-such-call", nil)

	assert.False(t, ok)
	assert.Empty(t, got.Routing.EventSurfaces("no-such-event"))
}
