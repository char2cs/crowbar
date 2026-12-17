package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenRegistry_AndToolset_BuildBothRoots(
	t *testing.T,
	built layers,
) {

	assert.True(t, built.registry != nil && built.toolset != nil)
}
