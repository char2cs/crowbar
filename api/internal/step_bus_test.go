package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenBus_BuildsTheBus(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.bus)
}
