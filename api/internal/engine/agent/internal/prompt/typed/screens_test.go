package typed_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type screenSource struct {
	terminalport.ScreenReader
	state terminal.ScreenState
}

func (s screenSource) AwaitScreen(
	_ context.Context,
	_ string,
	ready func(terminal.ScreenState) bool,
) error {
	ready(s.state)
	return nil
}

func TestNewScreens_ReadsTheScreenStateOfASession(t *testing.T) {
	want := terminal.ScreenState{Text: "> ", CursorCol: 2, BracketedPaste: true}

	var got terminal.ScreenState
	err := typed.NewScreens(screenSource{state: want}).Await(t.Context(), "term-1", func(shown terminal.ScreenState) bool {
		got = shown
		return true
	})

	require.NoError(t, err)
	assert.Equal(t, want, got)
}
