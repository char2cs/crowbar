package descriptor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestPaths_KeepsTheOrderOfTheTrimmedBranches(t *testing.T) {
	paths := descriptor.Paths(" first ", "second")

	require.Len(t, paths, 2)
	assert.Equal(t, "first", paths[0].Source())
	assert.Equal(t, "second", paths[1].Source())
	assert.Equal(t, "first", paths.Literal())
}
