package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenMCP_BuildsTheProtocolEngine(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.mcp)
}
