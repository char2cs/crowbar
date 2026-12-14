package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenExtension_BuildsTheExtensionHost(t *testing.T) {
	built := fullLayers(t)

	assert.True(t, built.extension != nil && built.storage != nil)
}
