package alloc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
)

func TestAllocGeneration_RepeatedAllocationsNeverReuseAPath(t *testing.T) {
	first := spy.Applied(t, allocateOf("feat-x"), nil)
	second := spy.Applied(t, allocateOf("feat-x"), &first)
	third := spy.Applied(t, allocateOf("feat-x"), &second)

	paths := map[string]bool{}
	for _, record := range third.Allocations {
		paths[record.Path] = true
	}
	require.Len(t, third.Allocations, 3)
	assert.Len(t, paths, 3)
	assert.Equal(t, spy.ExtDir+"feat-x.3", third.Allocations[2].Path)
}
