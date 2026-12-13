package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenAgent_BuildsTheAgentEngine(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.agent)
}
