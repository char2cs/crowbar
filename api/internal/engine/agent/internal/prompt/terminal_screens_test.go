package prompt_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var (
	_ prompt.Screens         = (*prompt.TerminalScreens)(nil)
	_ prompt.TermwaitScreens = port.TerminalScreen(nil)
)

type screenSource struct {
	state terminal.ScreenState
	err   error
}

func (s screenSource) Screen(
	string,
	uint64,
) (
	string,
	uint64,
	bool,
) {
	return s.state.Text, 0, false
}

func (s screenSource) ScreenState(
	string,
) (
	terminal.ScreenState,
	error,
) {
	return s.state, s.err
}

func TestTerminalScreensScreen(t *testing.T) {
	errGone := errors.New("session gone")
	cases := []struct {
		name    string
		source  screenSource
		want    terminal.ScreenState
		wantErr error
	}{
		{
			name:   "state of the session",
			source: screenSource{state: terminal.ScreenState{Text: "> ", CursorCol: 2, BracketedPaste: true}},
			want:   terminal.ScreenState{Text: "> ", CursorCol: 2, BracketedPaste: true},
		},
		{
			name:    "terminal error passes through",
			source:  screenSource{err: errGone},
			wantErr: errGone,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := prompt.NewTerminalScreens(tc.source).Screen("term-1")

			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}
