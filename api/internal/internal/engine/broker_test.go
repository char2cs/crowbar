package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func TestOpenBroker(t *testing.T) {
	out, shut, err := OpenBroker(t.Context(), testEnv(t), stack.Layers{})
	require.NoError(t, err)

	assert.NotNil(t, out.Broker)
	require.NotNil(t, out.State)
	require.NoError(t, shut(t.Context()))
	_, statErr := out.State.Stat(".")
	assert.Error(t, statErr, "the run directory root is closed")
}
