package composer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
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

func (s screenSource) AwaitScreen(
	_ context.Context,
	_ string,
	ready func(terminal.ScreenState) bool,
) error {
	ready(s.state)
	return s.err
}

func firstAwaited(
	ctx context.Context,
	source screenSource,
) (
	seen terminal.ScreenState,
	err error,
) {
	err = composer.NewReader(source).Await(ctx, "term-1", func(screen terminal.ScreenState) bool {
		seen = screen
		return true
	})
	return seen, err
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
			got, err := composer.NewReader(tc.source).Screen("term-1")

			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
			awaited, err := firstAwaited(t.Context(), tc.source)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, awaited)
		})
	}
}
