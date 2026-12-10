package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestOutboundCalls_ADescriptorWithoutTheGestureHasNoCall(t *testing.T) {
	w := newWorld(t)
	d, err := agent.StagesOf(w.agent).Descriptors.Get(t.Context(), claude, nil)
	require.NoError(t, err)

	_, _, ok := agent.NewOutboundCalls().OutboundCall(d, "no-such-call", nil)

	assert.False(t, ok)
}
