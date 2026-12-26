package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func TestOpenMCP(t *testing.T) {
	out, shut, err := OpenMCP(testEnv(t), stack.Layers{})

	require.NoError(t, err)
	assert.NotNil(t, out.Mcp)
	assert.Nil(t, shut)
}
