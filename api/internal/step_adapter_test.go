package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenAdapter_BuildsTheStores(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.adapters)
}
