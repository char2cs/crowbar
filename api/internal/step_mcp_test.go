package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenMCP_BuildsTheProtocolEngine(
	t *testing.T,
	built builtStack,
) {
	assert.NotNil(t, built.Mcp)
}
