package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestPromptAPI_ARunnerWithoutAConnectionIsNotConnectedAndRefusesPushes(t *testing.T) {
	w := newWorld(t)
	api := agent.NewPromptAPI(w.agent)

	err := api.Push(t.Context(), "r1", map[string]string{"text": "hi"})

	require.Error(t, err)
	assert.False(t, api.Connected("r1"))
}
