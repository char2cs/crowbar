package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func TestOpenWasm(t *testing.T) {
	out, shut, err := OpenWasm(t.Context(), testEnv(t), stack.Layers{})
	require.NoError(t, err)

	assert.NotNil(t, out.Wasm)
	assert.NoError(t, shut(t.Context()))
}
