package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenRegistry_AndToolset_BuildBothRoots(t *testing.T) {
	built := fullLayers(t)

	assert.True(t, built.registry != nil && built.toolset != nil)
}
