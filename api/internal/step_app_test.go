package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenApp_AndReconcile_BuildAndBootTheApplication(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.app)
}
