package deliver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/deliver"
)

func TestPromptHomes_HomeIsTheConfiguredCrowbarHome(t *testing.T) {
	home, err := deliver.NewPromptHomes("/crowbar").Home()

	require.NoError(t, err)
	assert.Equal(t, "/crowbar", home)
}
