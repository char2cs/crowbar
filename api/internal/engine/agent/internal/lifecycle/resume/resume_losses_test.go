package resume_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/surfacefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

func ledgerWithSession(
	t *testing.T,
	provider string,
	sessionID string,
) *preparefix.FakeLedger {
	t.Helper()
	store := preparefix.NewFakeLedger()
	row, err := session.Assign(ledger.State{}, provider, sessionID)
	require.NoError(t, err)
	_, _, err = store.Append(context.Background(), "t1", row)
	require.NoError(t, err)
	return store
}

func TestResumeLossesLoseRefused(t *testing.T) {
	store := ledgerWithSession(t, "codex", "s1")
	live := resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	live.MarkStarted("r1")
	losses := resume.NewLosses(store, live, connfix.NewConns())
	losses.LoseRefused(context.Background(), "t1", "codex", "s1", "gone", "r1")
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	conversation, known := st.Conversation("codex")
	require.True(t, known)
	require.Equal(t, session.ConversationLost, conversation.State)
	claim, ok := live.ClaimExit("r1")
	require.True(t, ok)
	require.Equal(t, model.AgentExitResumeFailed, claim.Cause)
}

func TestResumeLossesLoseRefusedExit(t *testing.T) {
	tests := []struct {
		name  string
		watch runlive.ResumeWatch
		code  int
		want  string
	}{
		{name: "no session to lose", watch: runlive.ResumeWatch{ThreadID: "t1", ProviderID: "codex"}},
		{
			name:  "exit that is not a refusal",
			watch: runlive.ResumeWatch{ThreadID: "t1", ProviderID: "codex", SessionID: "s1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := ledgerWithSession(t, "codex", "s1")
			tc.watch.Descriptor = surfacefix.ShippedDescriptor(t, "codex")
			losses := resume.NewLosses(store, resumefix.LiveWith(t, nil), connfix.NewConns())
			got := losses.LoseRefusedExit(context.Background(), "r1", runlive.RunnerExit{Code: tc.code, Resume: tc.watch})
			require.Equal(t, tc.want, got)
		})
	}
}

func TestResumeLossesLoseAPI(t *testing.T) {
	tests := []struct {
		name     string
		Cause    error
		wantLost bool
	}{
		{name: "an unrelated failure loses nothing", Cause: errors.New("x")},
		{name: "a refused session is lost", Cause: protocol.ErrApidriverSessionLost, wantLost: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := ledgerWithSession(t, "codex", "s1")
			conns := connfix.NewConns()
			losses := resume.NewLosses(store, resumefix.LiveWith(t, nil), conns)
			losses.LoseAPI(context.Background(), "t1", model.Runner{ID: "r1", ProviderID: "codex"}, "s1", tc.Cause)
			st, err := store.State(context.Background(), "t1")
			require.NoError(t, err)
			conversation, _ := st.Conversation("codex")
			require.Equal(t, tc.wantLost, conversation.State == session.ConversationLost)
		})
	}
}
