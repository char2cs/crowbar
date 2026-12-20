package compact_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compact"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/compactfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/invoke"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type compactCase struct {
	name       string
	surface    string
	Calls      *compactfix.FakeCalls
	prompts    *compactfix.FakePrompts
	wantErr    error
	wantText   string
	wantSubmit []string
}

func (c compactCase) run(
	t *testing.T,
) {
	t.Helper()
	compact := compact.NewThread(
		capabilityfix.NewCapabilities(c.surface, &spawn.AliasDescriptor{}), c.Calls, c.prompts, resumefix.LiveWith(t, nil), connfix.NewConns(),
	)
	err := compact.Compact(context.Background(), "t1")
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
	compactPrompt := &compactfix.FakeCalls{Ok: true, Wire: "prompt", Payload: map[string]string{"text": "/compact"}}
	tests := []compactCase{
		{name: "terminal surface refused", surface: model.SurfaceTerminal, Calls: &compactfix.FakeCalls{}, prompts: &compactfix.FakePrompts{}, wantErr: invoke.ErrCompactionOffSurface},
		{name: "no compaction gesture", surface: model.SurfaceChat, Calls: &compactfix.FakeCalls{}, prompts: &compactfix.FakePrompts{}, wantErr: problem.ErrNotFound},
		{name: "prompt gesture submits its text", surface: model.SurfaceChat, Calls: compactPrompt, prompts: &compactfix.FakePrompts{}, wantSubmit: []string{"/compact"}},
		{name: "prompt gesture without text", surface: model.SurfaceChat, Calls: &compactfix.FakeCalls{Ok: true, Wire: "prompt"}, prompts: &compactfix.FakePrompts{}, wantErr: problem.ErrInvalidArgument},
		{name: "prompt submit refused", surface: model.SurfaceChat, Calls: compactPrompt, prompts: &compactfix.FakePrompts{Err: errors.New("busy")}, wantText: "busy", wantSubmit: []string{"/compact"}},
		{name: "api gesture without a connection", surface: model.SurfaceChat, Calls: &compactfix.FakeCalls{Ok: true, Wire: "api"}, prompts: &compactfix.FakePrompts{}, wantErr: problem.ErrUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestCompactThreadCompactUnknownThread(t *testing.T) {
	compact := compact.NewThread(
		capabilityfix.NewCapabilities(model.SurfaceChat, &spawn.AliasDescriptor{}), &compactfix.FakeCalls{}, &compactfix.FakePrompts{}, resumefix.LiveWith(t, nil), connfix.NewConns(),
	)
	require.Error(t, compact.Compact(context.Background(), "nope"))
}
