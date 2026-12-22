package lookup_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestEventRouting_AnUndeclaredOutboundCallIsNotFound(t *testing.T) {
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), claude, nil)
	require.NoError(t, err)
	routing := lookup.NewEventRouting(mapping.NewOutboundRouting(d), mapping.NewOutbound(d))

	_, _, ok := routing.OutboundCall("no-such-call", nil)

	assert.False(t, ok)
	assert.Empty(t, routing.EventSurfaces("no-such-event"))
}
