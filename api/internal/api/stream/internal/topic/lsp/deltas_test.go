package lsp_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func TestDeltas_ADiagnosticsFactReachesTheScopesOfItsDirectory(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		fact    event.Fact
		cleared string
		want    []string
	}{
		{name: "a thread that works there", id: "t1", fact: event.Fact{Name: event.Diagnostics, Target: "/w/a"}, want: []string{`{"wsId":"t1","diagnostics":[{"filePath":"","range":{"start":{"line":0,"character":0},"end":{"line":0,"character":0}},"severity":"","message":"unused"}]}`}},
		{name: "a directory with no diagnostics left says so", id: "t1", cleared: "/w/a", fact: event.Fact{Name: event.Diagnostics, Target: "/w/a"}, want: []string{`{"wsId":"t1","diagnostics":[]}`}},
		{name: "another directory", id: "s1", fact: event.Fact{Name: event.Diagnostics, Target: "/w/a"}},
		{name: "an id that is gone", id: "nope", fact: event.Fact{Name: event.Diagnostics, Target: "/w/a"}},
		{name: "another fact", id: "t1", fact: event.Fact{Name: event.FsChanged, Target: "/w/a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := diagnosed()
			delete(held.held, tt.cleared)

			got, err := lsp.NewDeltas(located(), held).Deltas(t.Context(), subscription.Scope{Kind: subscription.Lsp, Key: tt.id}, tt.fact)

			require.NoError(t, err)
			assertDiagnostics(t, tt.want, got)
		})
	}
}

func assertDiagnostics(
	t *testing.T,
	want []string,
	got []topic.Delta,
) {
	t.Helper()
	require.Len(t, got, len(want))
	for i, data := range want {
		assert.Equal(t, wire.SignalDiagnostics, got[i].Frame.Kind)
		assert.JSONEq(t, data, string(got[i].Frame.Data))
	}
}

func TestDeltas_AFailingLookupFails(t *testing.T) {
	boom := errors.New("boom")
	deltas := lsp.NewDeltas(fakeLocator{err: boom}, diagnosed())

	_, err := deltas.Deltas(t.Context(), subscription.Scope{Kind: subscription.Lsp, Key: "t1"}, event.Fact{Name: event.Diagnostics})

	require.ErrorIs(t, err, boom)
}
