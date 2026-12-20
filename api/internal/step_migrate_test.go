package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func checkImportArgs_WireEverySession(
	t *testing.T,
	in builtStack,
) {
	args, err := importArgs(t.Context(), testEnv(t), in.Layers)

	require.NoError(t, err)
	assert.NotNil(t, args.Spaces)
	assert.NotNil(t, args.Folders)
	assert.NotNil(t, args.Threads)
	assert.NotNil(t, args.Pending)
	assert.NotNil(t, args.Drop)
	assert.NotNil(t, args.Handoff)
	assert.NotNil(t, args.Terminals)
	assert.NotNil(t, args.Moves)
	assert.NotNil(t, args.Clock)
}
