package shellstop_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/compactfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/invoke"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shellstop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type shellstopTextCase struct {
	name    string
	surface string
	runners []model.Runner
	Calls   *compactfix.FakeCalls
	wantErr error
	want    string
}

func (c shellstopTextCase) run(
	t *testing.T,
) {
	t.Helper()
	text := shellstop.NewText(capabilityfix.NewCapabilities(c.surface, &spawn.AliasDescriptor{}), c.Calls, resumefix.LiveWith(t, c.runners))
	got, err := text.Of(context.Background(), "t1", "sh-1")
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
		return
	}
	require.NoError(t, err)
	require.Equal(t, c.want, got)
	require.Equal(t, map[string]string{"session_id": "t1", "shell_id": "sh-1"}, c.Calls.Values[0])
}

func TestShellstopTextOf(t *testing.T) {
	live := []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	killText := map[string]string{"text": "kill sh-1"}
	tests := []shellstopTextCase{
		{name: "terminal surface refused", surface: model.SurfaceTerminal, runners: live, Calls: &compactfix.FakeCalls{}, wantErr: invoke.ErrShellStopOffSurface},
		{name: "no live agent", surface: model.SurfaceChat, Calls: &compactfix.FakeCalls{}, wantErr: problem.ErrConflict},
		{name: "no way to end a shell", surface: model.SurfaceChat, runners: live, Calls: &compactfix.FakeCalls{}, wantErr: problem.ErrNotFound},
		{name: "not a prompt", surface: model.SurfaceChat, runners: live, Calls: &compactfix.FakeCalls{Ok: true, Wire: "api"}, wantErr: problem.ErrInvalidArgument},
		{name: "prompt without text", surface: model.SurfaceChat, runners: live, Calls: &compactfix.FakeCalls{Ok: true, Wire: "prompt"}, wantErr: problem.ErrInvalidArgument},
		{name: "prompt text", surface: model.SurfaceChat, runners: live, Calls: &compactfix.FakeCalls{Ok: true, Wire: "prompt", Payload: killText}, want: "kill sh-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestShellstopTextOfUnknownThread(t *testing.T) {
	text := shellstop.NewText(capabilityfix.NewCapabilities(model.SurfaceChat, &spawn.AliasDescriptor{}), &compactfix.FakeCalls{}, resumefix.LiveWith(t, nil))
	_, err := text.Of(context.Background(), "nope", "sh-1")
	require.Error(t, err)
}
