package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type shellstopTextCase struct {
	name    string
	surface string
	runners []session.Runner
	calls   *fakeCalls
	wantErr error
	want    string
}

func (c shellstopTextCase) run(
	t *testing.T,
) {
	t.Helper()
	text := lifecycle.NewShellstopText(newCapabilities(c.surface, &spawn.AliasDescriptor{}), c.calls, liveWith(t, c.runners))
	got, err := text.Of(context.Background(), "t1", "sh-1")
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
		return
	}
	require.NoError(t, err)
	require.Equal(t, c.want, got)
	require.Equal(t, map[string]string{"session_id": "t1", "shell_id": "sh-1"}, c.calls.values[0])
}

func TestShellstopTextOf(t *testing.T) {
	live := []session.Runner{{ID: "r1", CurrentChatID: "t1"}}
	killText := map[string]string{"text": "kill sh-1"}
	tests := []shellstopTextCase{
		{name: "terminal surface refused", surface: session.SurfaceTerminal, runners: live, calls: &fakeCalls{}, wantErr: lifecycle.ErrShellStopOffSurface},
		{name: "no live agent", surface: session.SurfaceChat, calls: &fakeCalls{}, wantErr: problem.ErrConflict},
		{name: "no way to end a shell", surface: session.SurfaceChat, runners: live, calls: &fakeCalls{}, wantErr: problem.ErrNotFound},
		{name: "not a prompt", surface: session.SurfaceChat, runners: live, calls: &fakeCalls{ok: true, wire: "api"}, wantErr: problem.ErrInvalidArgument},
		{name: "prompt without text", surface: session.SurfaceChat, runners: live, calls: &fakeCalls{ok: true, wire: "prompt"}, wantErr: problem.ErrInvalidArgument},
		{name: "prompt text", surface: session.SurfaceChat, runners: live, calls: &fakeCalls{ok: true, wire: "prompt", payload: killText}, want: "kill sh-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestShellstopTextOfUnknownThread(t *testing.T) {
	text := lifecycle.NewShellstopText(newCapabilities(session.SurfaceChat, &spawn.AliasDescriptor{}), &fakeCalls{}, liveWith(t, nil))
	_, err := text.Of(context.Background(), "nope", "sh-1")
	require.Error(t, err)
}
