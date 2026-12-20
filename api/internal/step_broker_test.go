package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenBroker_BuildsTheBrokerAndItsRunDirectory(
	t *testing.T,
	built layers,
) {
	assert.True(t, built.broker.Runner != nil && built.state != nil)
}
