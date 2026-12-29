package live_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/live"
)

type bracketedScreen struct{}

func (bracketedScreen) Screen(
	string,
	uint64,
) (
	string,
	uint64,
	bool,
) {
	return "", 0, false
}

func (bracketedScreen) ScreenState(
	string,
) (
	terminal.ScreenState,
	error,
) {
	return terminal.ScreenState{BracketedPaste: true}, nil
}

func (bracketedScreen) AwaitScreen(
	_ context.Context,
	_ string,
	ready func(terminal.ScreenState) bool,
) error {
	ready(terminal.ScreenState{BracketedPaste: true})
	return nil
}

func TestTerminalStages_ReadTheScreenPort(t *testing.T) {
	stages := live.NewTerminalStages(bracketedScreen{})

	paste, err := stages.BracketedPaste.BracketedPaste("s1")
	require.NoError(t, err)
	var screen terminal.ScreenState
	err = stages.Screens.Await(t.Context(), "s1", func(shown terminal.ScreenState) bool {
		screen = shown
		return true
	})

	require.NoError(t, err)
	assert.True(t, paste)
	assert.True(t, screen.BracketedPaste)
}
