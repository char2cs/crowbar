package screen_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/screen"
)

func TestNewTerminalScreens(t *testing.T) {
	d, err := descriptor.New("").Get(t.Context(), "claude", nil)
	require.NoError(t, err)
	screens := screen.NewTerminalScreens(d)

	_, prompted := screens.MatchTerminalPrompt("")
	_, noticed := screens.MatchTerminalNotice("")

	assert.False(t, prompted)
	assert.False(t, noticed)
}
