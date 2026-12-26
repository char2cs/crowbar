package filter_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/filter"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeGate struct {
	err   error
	asked []subscription.Scope
}

func (g *fakeGate) Admit(
	_ context.Context,
	scope subscription.Scope,
) error {
	g.asked = append(g.asked, scope)
	return g.err
}

func filled(
	n int,
) (
	f *filter.Filter,
) {
	f = filter.New()
	for i := range n {
		f.Hold(subscription.Scope{Kind: subscription.Doc, Key: fmt.Sprint(i)})
	}
	return f
}

func TestAdmission_Admit(t *testing.T) {
	tests := []struct {
		name  string
		raw   string
		held  *filter.Filter
		gate  *fakeGate
		code  problem.Code
		asked int
	}{
		{name: "gated scope admitted", raw: "space:s1", held: filter.New(), gate: &fakeGate{}, asked: 1},
		{name: "ungated kind admitted", raw: "operations", held: filter.New(), gate: &fakeGate{}},
		{name: "gate refusal keeps its code", raw: "space:s1", held: filter.New(), gate: &fakeGate{err: problem.ErrNotFound}, code: problem.NotFound, asked: 1},
		{name: "unknown kind", raw: "ws:w1", held: filter.New(), gate: &fakeGate{}, code: problem.InvalidArgument},
		{name: "too long", raw: "doc:" + strings.Repeat("a", wire.MaxScopeLen), held: filter.New(), gate: &fakeGate{}, code: problem.InvalidArgument},
		{name: "full filter refuses a new scope", raw: "chat:new", held: filled(wire.MaxScopes), gate: &fakeGate{}, code: problem.InvalidArgument},
		{name: "held scope skips the limit and the gate", raw: "doc:0", held: filled(wire.MaxScopes), gate: &fakeGate{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			admission := filter.NewAdmission(map[subscription.Kind]subscription.Gate{
				subscription.Space: tt.gate,
				subscription.Chat:  tt.gate,
				subscription.Doc:   tt.gate,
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
	scope subscription.Scope,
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
