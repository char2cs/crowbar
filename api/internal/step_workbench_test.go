package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenWorkbench_BuildsEveryCapability(
	t *testing.T,
	built builtStack,
) {
	assert.NotNil(t, built.Bench.Terminal)
}
