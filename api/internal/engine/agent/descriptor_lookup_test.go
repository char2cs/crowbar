package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestDescriptorLookup_ResolvesKnownProvidersAndRefusesUnknownOnes(t *testing.T) {
	w := newWorld(t)
	lookup := agent.NewDescriptorLookup(w.agent)

	d, err := lookup.Get(t.Context(), claude)
	_, unknown := lookup.Get(t.Context(), "no-such-provider")

	require.NoError(t, err)
	assert.Equal(t, claude, d.ID)
	require.Error(t, unknown)
}
