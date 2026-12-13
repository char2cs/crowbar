package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenHub_BuildsTheStreamHub(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.hub)
}
