package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAllocGeneration_RepeatedAllocationsNeverReuseAPath(t *testing.T) {
	first := Applied(t, allocateOf("feat-x"), nil)
	second := Applied(t, allocateOf("feat-x"), &first)
	third := Applied(t, allocateOf("feat-x"), &second)

	paths := map[string]bool{}
	for _, record := range third.Allocations {
		paths[record.Path] = true
	}
	require.Len(t, third.Allocations, 3)
	assert.Len(t, paths, 3)
	assert.Equal(t, ExtDir+"feat-x.3", third.Allocations[2].Path)
}
