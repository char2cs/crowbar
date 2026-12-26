package relay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
)

func TestOutboundCalls_ADescriptorWithoutTheGestureHasNoCall(t *testing.T) {
	d, err := descriptor.New(t.TempDir()).Get(t.Context(), "claude", nil)
	require.NoError(t, err)

	_, _, ok := relay.OutboundCall(d, "no-such-call", nil)

	assert.False(t, ok)
}
