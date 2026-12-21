package invoke_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/invoke"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/capcall"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type compactCase struct {
	name       string
	surface    string
	Calls      *invoke.FakeCalls
	prompts    *invoke.FakePrompts
	wantErr    error
	wantText   string
	wantSubmit []string
}

func (c compactCase) run(
	t *testing.T,
) {
	t.Helper()
	compaction := invoke.NewCompaction(
		invoke.NewCapabilities(c.surface, &spawn.AliasDescriptor{}).Of, c.Calls.OutboundCall, c.prompts.Submit, invoke.LiveWith(t, nil), invoke.NewConns(),
	)
	err := compaction.Compact(context.Background(), "t1")
	requireErrorMatching(t, err, c.wantErr, c.wantText)
	require.Equal(t, c.wantSubmit, c.prompts.Texts)
}

func requireErrorMatching(
	t *testing.T,
	err error,
	wantErr error,
	wantText string,
) {
	t.Helper()
	if wantErr == nil && wantText == "" {
		require.NoError(t, err)
		return
	}
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
	}
	if wantText != "" {
		require.ErrorContains(t, err, wantText)
	}
}

func TestCompactThreadCompact(t *testing.T) {
	compactPrompt := &invoke.FakeCalls{Ok: true, Wire: "prompt", Payload: map[string]string{"text": "/compact"}}
	tests := []compactCase{
		{name: "terminal surface refused", surface: model.SurfaceTerminal, Calls: &invoke.FakeCalls{}, prompts: &invoke.FakePrompts{}, wantErr: capcall.ErrCompactionOffSurface},
		{name: "no compaction gesture", surface: model.SurfaceChat, Calls: &invoke.FakeCalls{}, prompts: &invoke.FakePrompts{}, wantErr: problem.ErrNotFound},
		{name: "prompt gesture submits its text", surface: model.SurfaceChat, Calls: compactPrompt, prompts: &invoke.FakePrompts{}, wantSubmit: []string{"/compact"}},
		{name: "prompt gesture without text", surface: model.SurfaceChat, Calls: &invoke.FakeCalls{Ok: true, Wire: "prompt"}, prompts: &invoke.FakePrompts{}, wantErr: problem.ErrInvalidArgument},
		{name: "prompt submit refused", surface: model.SurfaceChat, Calls: compactPrompt, prompts: &invoke.FakePrompts{Err: errors.New("busy")}, wantText: "busy", wantSubmit: []string{"/compact"}},
		{name: "api gesture without a connection", surface: model.SurfaceChat, Calls: &invoke.FakeCalls{Ok: true, Wire: "api"}, prompts: &invoke.FakePrompts{}, wantErr: problem.ErrUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestCompactThreadCompactUnknownThread(t *testing.T) {
	compaction := invoke.NewCompaction(
		invoke.NewCapabilities(model.SurfaceChat, &spawn.AliasDescriptor{}).Of, (&invoke.FakeCalls{}).OutboundCall, (&invoke.FakePrompts{}).Submit, invoke.LiveWith(t, nil), invoke.NewConns(),
	)
	require.Error(t, compaction.Compact(context.Background(), "nope"))
}
