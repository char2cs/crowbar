package typed_test

import (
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

func (s screenSource) ScreenState(
	string,
) (
	terminal.ScreenState,
	error,
) {
	return s.state, nil
}

func TestNewScreens_ReadsTheScreenStateOfASession(t *testing.T) {
	want := terminal.ScreenState{Text: "> ", CursorCol: 2, BracketedPaste: true}

	got, err := typed.NewScreens(screenSource{state: want}).Screen("term-1")

	require.NoError(t, err)
	assert.Equal(t, want, got)
}
