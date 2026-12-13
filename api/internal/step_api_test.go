package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenAPI_BuildsTheHandler(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.api)
}
