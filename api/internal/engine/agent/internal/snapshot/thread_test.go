package snapshot_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func TestThreadConversationIsTheLiveRunnersProviderElseTheRecords(t *testing.T) {
	facts := snapshot.FactsOf(boundTo(t, [2]string{"p1", "S1"}, [2]string{"p2", "X1"}))
	tests := []struct {
		name        string
		live        *session.Runner
		wantSession string
		wantOK      bool
	}{
		{"dormant uses the record's provider", nil, "S1", true},
		{"a live runner on another provider", &session.Runner{ProviderID: "p2"}, "X1", true},
		{"a provider the thread never bound", &session.Runner{ProviderID: "p3"}, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			view := snapshot.Thread{Record: record.Record{ProviderID: "p1"}, Live: tc.live, Ledger: facts}

			conversation, ok := view.Conversation()

			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantSession, conversation.SessionID)
		})
	}
}

func TestThreadConversationWithoutFactsHasNone(t *testing.T) {
	_, ok := snapshot.Thread{}.Conversation()

	require.False(t, ok)
}
