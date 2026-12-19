package stream_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeGate struct {
	err   error
	asked []stream.Scope
}

func (g *fakeGate) Admit(
	_ context.Context,
	scope stream.Scope,
) error {
	g.asked = append(g.asked, scope)
	return g.err
}

func filled(
	n int,
) (
	f *stream.Filter,
) {
	f = stream.NewFilter()
	for i := range n {
		f.Hold(stream.Scope{Kind: stream.ScopeDoc, Key: fmt.Sprint(i)})
	}
	return f
}

func TestAdmission_Admit(t *testing.T) {
	tests := []struct {
		name  string
		raw   string
		held  *stream.Filter
		gate  *fakeGate
		code  problem.Code
		asked int
	}{
		{name: "gated scope admitted", raw: "space:s1", held: stream.NewFilter(), gate: &fakeGate{}, asked: 1},
		{name: "ungated kind admitted", raw: "operations", held: stream.NewFilter(), gate: &fakeGate{}},
		{name: "gate refusal keeps its code", raw: "space:s1", held: stream.NewFilter(), gate: &fakeGate{err: problem.ErrNotFound}, code: problem.NotFound, asked: 1},
		{name: "unknown kind", raw: "ws:w1", held: stream.NewFilter(), gate: &fakeGate{}, code: problem.InvalidArgument},
		{name: "too long", raw: "doc:" + strings.Repeat("a", wire.MaxScopeLen), held: stream.NewFilter(), gate: &fakeGate{}, code: problem.InvalidArgument},
		{name: "full filter refuses a new scope", raw: "chat:new", held: filled(wire.MaxScopes), gate: &fakeGate{}, code: problem.InvalidArgument},
		{name: "held scope skips the limit and the gate", raw: "doc:0", held: filled(wire.MaxScopes), gate: &fakeGate{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			admission := stream.NewScopeAdmission(map[stream.ScopeKind]stream.ScopeGate{
				stream.ScopeSpace: tt.gate,
				stream.ScopeChat:  tt.gate,
				stream.ScopeDoc:   tt.gate,
			})

			scope, err := admission.Admit(t.Context(), tt.raw, tt.held)

			assert.Len(t, tt.gate.asked, tt.asked)
			assertAdmitted(t, tt.raw, scope, err, tt.code)
		})
	}
}

func assertAdmitted(
	t *testing.T,
	raw string,
	scope stream.Scope,
	err error,
	code problem.Code,
) {
	t.Helper()
	if code != "" {
		require.Error(t, err)
		assert.Equal(t, code, problem.CodeOf(err))
		return
	}
	require.NoError(t, err)
	assert.Equal(t, raw, scope.String())
}
