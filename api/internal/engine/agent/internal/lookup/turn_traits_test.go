package lookup_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestTurnTraits_ReadTheProvidersTurnBehaviour(t *testing.T) {
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), claude, nil)
	require.NoError(t, err)
	traits := lookup.NewTurnTraits(d, mapping.NewAnswerRenderer(d), mapping.NewOutboundRouting(d))

	assert.Equal(t, d.Session.Persists, traits.SessionPersists())
	assert.False(t, traits.OpensTurn("no-such-event"))
	assert.False(t, traits.AnswerEndsAtAction() && traits.OpensTurn("no-such-event"))
}
