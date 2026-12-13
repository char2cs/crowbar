package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenBroker_BuildsTheBrokerAndItsRunDirectory(t *testing.T) {
	built := fullLayers(t)

	assert.True(t, built.broker != nil && built.state != nil)
}
