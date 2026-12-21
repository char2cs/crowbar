package convert_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgersession "github.com/char2cs/crowbar/api/internal/domain/ledger/session"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func TestConvertChat_BindsTheNewestSessionThatHasTurns(t *testing.T) {
	res := fixture.Convert(t, fixture.ChatA(), fixture.Nobody)

	assert.Equal(t, []ledgersession.Bound{
		{Provider: "claude", SessionID: "S-old", Cause: ledgersession.CauseAnnounced},
		{Provider: "claude", SessionID: "S-new", Cause: ledgersession.CauseAnnounced},
		{Provider: "claude", SessionID: "S-old", Cause: ledgersession.CauseAnnounced},
	}, bodies[ledgersession.Bound](t, res, ledgerrow.KindSessionBound), "each when it began, the current one again last")
	st := fold(res)
	current, ok := st.Conversation("claude")
	require.True(t, ok)
	assert.Equal(t, "S-old", current.SessionID, "S-new was active later, but no turn ran on it")
	assert.True(t, current.Resumable(), "its turns ran on it, so the next prompt resumes it")
	assert.Equal(t, []string{"S-old", "S-new"}, sessionsOf(st.Conversations()), "the history keeps both, oldest first")
}

func TestConvertChat_FallsBackToTheLastActiveConversation(t *testing.T) {
	in := fixture.ChatB()
	in.Conversations = append(in.Conversations, dialogue.Conversation{
		ChatID: in.ChatID, ProviderID: "codex", SessionID: "S-b0", FirstSeenAt: fixture.At(8, 0, 0), LastActiveAt: fixture.At(9, 45, 0),
	})

	st := fold(fixture.Convert(t, in, fixture.Nobody))

	current, ok := st.Conversation("codex")
	require.True(t, ok)
	assert.Equal(t, "S-b0", current.SessionID, "no turn names a session, so the one last active is current")
	assert.True(t, current.Resumable(), "the turns that name no session ran on the current one")
}

func TestConvertChat_ASessionAnotherChatOwnsIsAConflictMarker(t *testing.T) {
	owner := func(
		provider string,
		sessionID string,
	) (
		string,
		bool,
	) {
		return "chat-other", provider == "codex" && sessionID == "S-b"
	}

	res := fixture.Convert(t, fixture.ChatB(), owner)

	assert.Empty(t, fixture.RowsOf(res, ledgerrow.KindSessionBound), "a conflict never reaches the session index")
	assert.Contains(t, bodies[ledgermarker.Marker](t, res, ledgerrow.KindMarker),
		ledgermarker.Marker{Kind: ledgermarker.SessionConflict, Detail: "S-b"})
	_, bound := fold(res).Conversation("codex")
	assert.False(t, bound)
	for _, started := range bodies[ledgerturn.Started](t, res, ledgerrow.KindTurnStarted) {
		assert.Empty(t, started.SessionID, "no turn claims the other chat's session")
	}
}

func TestConvertChat_ASessionThisChatOwnsStaysBound(t *testing.T) {
	owner := func(
		string,
		string,
	) (
		string,
		bool,
	) {
		return "chat-b", true
	}

	res := fixture.Convert(t, fixture.ChatB(), owner)

	assert.Len(t, fixture.RowsOf(res, ledgerrow.KindSessionBound), 1)
}

func sessionsOf(convs []conversation.Conversation) (
	out []string,
) {
	for _, c := range convs {
		out = append(out, c.SessionID)
	}
	return out
}
