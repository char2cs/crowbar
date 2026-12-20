package typed_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSenderSend_TypesDuringATurnOrCompactionOnlyWhereTheProviderAcceptsIt(t *testing.T) {
	cases := []struct {
		name   string
		during []string
		kind   ledger.Kind
		body   any
		typed  bool
	}{
		{"a turn the provider accepts", []string{"turn"}, ledger.KindTurnStarted, session.TurnStarted{RunnerID: runnerID, Provider: "claude"}, true},
		{"a turn the provider refuses", nil, ledger.KindTurnStarted, session.TurnStarted{RunnerID: runnerID, Provider: "claude"}, false},
		{"a compaction the provider accepts", []string{"compaction"}, ledger.KindMarker, session.Marker{Kind: session.MarkerCompactionStarted}, true},
		{"a compaction the provider refuses", nil, ledger.KindMarker, session.Marker{Kind: session.MarkerCompactionStarted}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newTyping(t)
			f.desc.Presentation.PromptSubmit.Type.AcceptsDuring = tc.during
			row, err := ledger.NewRow(tc.kind, "T-1", "", tc.body)
			require.NoError(t, err)
			_, _, err = f.ledger.Append(t.Context(), threadID, row)
			require.NoError(t, err)

			_, handled, err := f.send(t, "hello")

			if tc.typed {
				require.NoError(t, err)
				assert.True(t, handled)
				assert.Len(t, f.term.writes, 1)
				return
			}
			require.NoError(t, err)
			assert.False(t, handled)
			assert.Empty(t, f.term.writes)
		})
	}
}
