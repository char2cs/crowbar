package state_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/threadfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
)

func TestThreadConversationIsTheLiveRunnersProviderElseTheRecords(t *testing.T) {
	facts := state.FactsOf(threadfix.BoundTo(t, [2]string{"p1", "S1"}, [2]string{"p2", "X1"}))
	tests := []struct {
		name        string
		Live        *model.Runner
		wantSession string
		wantOK      bool
	}{
		{"dormant uses the record's provider", nil, "S1", true},
		{"a live runner on another provider", &model.Runner{ProviderID: "p2"}, "X1", true},
		{"a provider the thread never bound", &model.Runner{ProviderID: "p3"}, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			view := state.Thread{Record: record.Record{ProviderID: "p1"}, Live: tc.Live, Ledger: facts}

			conversation, ok := view.Conversation()

			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantSession, conversation.SessionID)
		})
	}
}

func TestThreadConversationWithoutFactsHasNone(t *testing.T) {
	_, ok := state.Thread{}.Conversation()

	require.False(t, ok)
}
