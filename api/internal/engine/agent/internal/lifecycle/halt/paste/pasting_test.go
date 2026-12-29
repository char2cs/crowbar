package paste_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/paste"
)

type screenSource struct {
	state terminal.ScreenState
	Err   error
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
	return s.state, s.Err
}

func (s screenSource) AwaitScreen(
	_ context.Context,
	_ string,
	ready func(terminal.ScreenState) bool,
) error {
	ready(s.state)
	return s.Err
}

func TestStopBracketedPasteBracketedPaste(t *testing.T) {
	errGone := errors.New("session gone")
	cases := []struct {
		name    string
		source  screenSource
		want    bool
		wantErr error
	}{
		{name: "bracketed", source: screenSource{state: terminal.ScreenState{BracketedPaste: true}}, want: true},
		{name: "not bracketed", source: screenSource{}},
		{name: "terminal error", source: screenSource{Err: errGone}, wantErr: errGone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := paste.NewBracketed(tc.source).BracketedPaste("term-1")

			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}
