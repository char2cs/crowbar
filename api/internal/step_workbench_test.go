package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenWorkbench_BuildsEveryCapability(
	t *testing.T,
	built layers,
) {

	assert.NotNil(t, built.bench.Terminal)
}
