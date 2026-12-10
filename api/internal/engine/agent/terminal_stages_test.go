package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTerminalStages_ReadTheScreenPort(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)

	paste, err := stages.BracketedPaste.BracketedPaste("s1")
	require.NoError(t, err)
	screen, err := stages.Screens.Screen("s1")

	require.NoError(t, err)
	assert.True(t, paste)
	assert.True(t, screen.BracketedPaste)
}
