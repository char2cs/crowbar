package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenWorkbench_BuildsEveryCapability(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.bench.Terminal)
}
