package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenBus_BuildsTheBus(
	t *testing.T,
	built layers,
) {

	assert.NotNil(t, built.bus)
}
