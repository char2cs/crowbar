package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestTerminalScreens_ABlankScreenMatchesNeitherPromptNorNotice(t *testing.T) {
	w := newWorld(t)
	d, err := agent.StagesOf(w.agent).Descriptors.Get(t.Context(), claude, nil)
	require.NoError(t, err)
	screens := agent.NewTerminalScreens(d)

	_, prompted := screens.MatchTerminalPrompt("")
	_, noticed := screens.MatchTerminalNotice("")

	assert.False(t, prompted)
	assert.False(t, noticed)
}
