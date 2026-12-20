package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenBus_BuildsTheBus(
	t *testing.T,
	built builtStack,
) {
	assert.NotNil(t, built.Bus)
}
