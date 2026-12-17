package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenMCP_BuildsTheProtocolEngine(
	t *testing.T,
	built layers,
) {

	assert.NotNil(t, built.mcp)
}
