package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type fakeCalls struct {
	wire    string
	payload map[string]string
	ok      bool
	kinds   []string
	values  []map[string]string
}

func (c *fakeCalls) OutboundCall(
	_ *spawn.AliasDescriptor,
	kind string,
	values map[string]string,
) (
	string,
	map[string]string,
	bool,
) {
	c.kinds = append(c.kinds, kind)
	c.values = append(c.values, values)
	return c.wire, c.payload, c.ok
}

type fakePrompts struct {
	err       error
	texts     []string
	requestID []string
}

func (p *fakePrompts) Submit(
	_ context.Context,
	_ string,
	text string,
	requestID string,
) error {
	p.texts = append(p.texts, text)
	p.requestID = append(p.requestID, requestID)
	return p.err
}

type compactCase struct {
	name       string
	surface    string
	calls      *fakeCalls
	prompts    *fakePrompts
	wantErr    error
	wantText   string
	wantSubmit []string
}

func (c compactCase) run(
	t *testing.T,
) {
	t.Helper()
	compact := lifecycle.NewCompactThread(
		newCapabilities(c.surface, &spawn.AliasDescriptor{}), c.calls, c.prompts, liveWith(t, nil), newConns(),
	)
	err := compact.Compact(context.Background(), "t1")
	requireErrorMatching(t, err, c.wantErr, c.wantText)
	require.Equal(t, c.wantSubmit, c.prompts.texts)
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
	compactPrompt := &fakeCalls{ok: true, wire: "prompt", payload: map[string]string{"text": "/compact"}}
	tests := []compactCase{
		{name: "terminal surface refused", surface: session.SurfaceTerminal, calls: &fakeCalls{}, prompts: &fakePrompts{}, wantErr: lifecycle.ErrCompactionOffSurface},
		{name: "no compaction gesture", surface: session.SurfaceChat, calls: &fakeCalls{}, prompts: &fakePrompts{}, wantErr: problem.ErrNotFound},
		{name: "prompt gesture submits its text", surface: session.SurfaceChat, calls: compactPrompt, prompts: &fakePrompts{}, wantSubmit: []string{"/compact"}},
		{name: "prompt gesture without text", surface: session.SurfaceChat, calls: &fakeCalls{ok: true, wire: "prompt"}, prompts: &fakePrompts{}, wantErr: problem.ErrInvalidArgument},
		{name: "prompt submit refused", surface: session.SurfaceChat, calls: compactPrompt, prompts: &fakePrompts{err: errors.New("busy")}, wantText: "busy", wantSubmit: []string{"/compact"}},
		{name: "api gesture without a connection", surface: session.SurfaceChat, calls: &fakeCalls{ok: true, wire: "api"}, prompts: &fakePrompts{}, wantErr: problem.ErrUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestCompactThreadCompactUnknownThread(t *testing.T) {
	compact := lifecycle.NewCompactThread(
		newCapabilities(session.SurfaceChat, &spawn.AliasDescriptor{}), &fakeCalls{}, &fakePrompts{}, liveWith(t, nil), newConns(),
	)
	require.Error(t, compact.Compact(context.Background(), "nope"))
}
