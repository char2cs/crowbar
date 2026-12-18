package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

func ledgerWithSession(
	t *testing.T,
	provider string,
	sessionID string,
) *fakeLedger {
	t.Helper()
	store := newFakeLedger()
	row, err := transcript.LedgerAssign(transcript.AliasLedgerState{}, provider, sessionID)
	require.NoError(t, err)
	_, _, err = store.Append(context.Background(), "t1", row)
	require.NoError(t, err)
	return store
}

func TestResumeLossesLoseRefused(t *testing.T) {
	store := ledgerWithSession(t, "codex", "s1")
	live := liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1"}})
	live.MarkStarted("r1")
	losses := lifecycle.NewResumeLosses(store, live, newConns())
	losses.LoseRefused(context.Background(), "t1", "codex", "s1", "gone", "r1")
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	conversation, known := st.Conversation("codex")
	require.True(t, known)
	require.Equal(t, transcript.LedgerConversationLost, conversation.State)
	claim, ok := live.ClaimExit("r1")
	require.True(t, ok)
	require.Equal(t, exit.ResumeFailed, claim.Cause)
}

func TestResumeLossesLoseRefusedExit(t *testing.T) {
	tests := []struct {
		name  string
		watch lifecycle.ResumeWatch
		code  int
		want  string
	}{
		{name: "no session to lose", watch: lifecycle.ResumeWatch{ThreadID: "t1", ProviderID: "codex"}},
		{
			name:  "exit that is not a refusal",
			watch: lifecycle.ResumeWatch{ThreadID: "t1", ProviderID: "codex", SessionID: "s1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := ledgerWithSession(t, "codex", "s1")
			tc.watch.Descriptor = shippedDescriptor(t, "codex")
			losses := lifecycle.NewResumeLosses(store, liveWith(t, nil), newConns())
			got := losses.LoseRefusedExit(context.Background(), "r1", lifecycle.RunnerExit{Code: tc.code, Resume: tc.watch})
			require.Equal(t, tc.want, got)
		})
	}
}

func TestResumeLossesLoseAPI(t *testing.T) {
	tests := []struct {
		name     string
		cause    error
		wantLost bool
	}{
		{name: "an unrelated failure loses nothing", cause: errors.New("x")},
		{name: "a refused session is lost", cause: protocol.ErrApidriverSessionLost, wantLost: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := ledgerWithSession(t, "codex", "s1")
			conns := newConns()
			losses := lifecycle.NewResumeLosses(store, liveWith(t, nil), conns)
			losses.LoseAPI(context.Background(), "t1", session.Runner{ID: "r1", ProviderID: "codex"}, "s1", tc.cause)
			st, err := store.State(context.Background(), "t1")
			require.NoError(t, err)
			conversation, _ := st.Conversation("codex")
			require.Equal(t, tc.wantLost, conversation.State == transcript.LedgerConversationLost)
		})
	}
}
