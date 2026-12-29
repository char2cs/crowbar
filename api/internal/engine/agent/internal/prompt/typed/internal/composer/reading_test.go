package composer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/stretchr/testify/assert"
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

func TestTerminalScreens_TellWhetherTheCLIIsAtWork(t *testing.T) {
	working := composer.NewReader(screenSource{state: terminal.ScreenState{Text: "❯\u00a0\n  esc to interrupt"}})
	gone := composer.NewReader(screenSource{err: errors.New("session gone")})

	assert.True(t, working.AtWork(claude(t), "term-1"))
	assert.False(t, gone.AtWork(claude(t), "term-1"))
	require.NoError(t, working.AwaitRest(t.Context(), claude(t), "term-1"))
	require.Error(t, gone.AwaitRest(t.Context(), claude(t), "term-1"))
	require.NoError(t, gone.AwaitRest(t.Context(), &mapping.AliasDescriptor{}, "term-1"), "a CLI that never says it works")
	unknown := composer.NewReader(screenSource{state: terminal.ScreenState{Text: "half a pic"}})
	assert.True(t, unknown.AtWork(claude(t), "term-1"), "not known is not at rest")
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
			awaited, err := firstAwaited(t.Context(), tc.source)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, awaited)
		})
	}
}
