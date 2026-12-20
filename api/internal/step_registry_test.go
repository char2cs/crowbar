package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenRegistry_AndToolset_BuildBothRoots(
	t *testing.T,
	built builtStack,
) {
	assert.True(t, built.Registry != nil && built.Toolset != nil)
}
