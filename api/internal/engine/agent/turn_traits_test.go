package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTurnTraits_ReadTheProvidersTurnBehaviour(t *testing.T) {
	w := newWorld(t)
	d, err := agent.StagesOf(w.agent).Descriptors.Get(t.Context(), claude, nil)
	require.NoError(t, err)
	traits := agent.NewTurnTraits(d)

	assert.Equal(t, d.Session.Persists, traits.SessionPersists())
	assert.False(t, traits.OpensTurn("no-such-event"))
	assert.False(t, traits.AnswerEndsAtAction() && traits.OpensTurn("no-such-event"))
}
