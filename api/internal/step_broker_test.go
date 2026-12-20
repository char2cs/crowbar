package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenBroker_BuildsTheBrokerAndItsRunDirectory(
	t *testing.T,
	built builtStack,
) {
	assert.True(t, built.Broker != nil && built.State != nil)
}
