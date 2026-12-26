package compaction_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compaction"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/capcall"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type compactCase struct {
	name       string
	surface    string
	Calls      *compaction.FakeCalls
	prompts    *compaction.FakePrompts
	wantErr    error
	wantText   string
	wantSubmit []string
}

func (c compactCase) run(
	t *testing.T,
) {
	t.Helper()
	compactor := compaction.New(
		compaction.NewCapabilities(c.surface, &spawn.AliasDescriptor{}).Of, c.Calls.OutboundCall, c.prompts.Submit, compaction.LiveWith(t, nil), compaction.NewConns(),
	)
	err := compactor.Compact(context.Background(), "t1")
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
	compactPrompt := &compaction.FakeCalls{Ok: true, Wire: "prompt", Payload: map[string]string{"text": "/compact"}}
	tests := []compactCase{
		{name: "terminal surface refused", surface: model.SurfaceTerminal, Calls: &compaction.FakeCalls{}, prompts: &compaction.FakePrompts{}, wantErr: capcall.ErrCompactionOffSurface},
		{name: "no compaction gesture", surface: model.SurfaceChat, Calls: &compaction.FakeCalls{}, prompts: &compaction.FakePrompts{}, wantErr: problem.ErrNotFound},
		{name: "prompt gesture submits its text", surface: model.SurfaceChat, Calls: compactPrompt, prompts: &compaction.FakePrompts{}, wantSubmit: []string{"/compact"}},
		{name: "prompt gesture without text", surface: model.SurfaceChat, Calls: &compaction.FakeCalls{Ok: true, Wire: "prompt"}, prompts: &compaction.FakePrompts{}, wantErr: problem.ErrInvalidArgument},
		{name: "prompt submit refused", surface: model.SurfaceChat, Calls: compactPrompt, prompts: &compaction.FakePrompts{Err: errors.New("busy")}, wantText: "busy", wantSubmit: []string{"/compact"}},
		{name: "api gesture without a connection", surface: model.SurfaceChat, Calls: &compaction.FakeCalls{Ok: true, Wire: "api"}, prompts: &compaction.FakePrompts{}, wantErr: problem.ErrUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestCompactThreadCompactUnknownThread(t *testing.T) {
	compactor := compaction.New(
		compaction.NewCapabilities(model.SurfaceChat, &spawn.AliasDescriptor{}).Of, (&compaction.FakeCalls{}).OutboundCall, (&compaction.FakePrompts{}).Submit, compaction.LiveWith(t, nil), compaction.NewConns(),
	)
	require.Error(t, compactor.Compact(context.Background(), "nope"))
}
