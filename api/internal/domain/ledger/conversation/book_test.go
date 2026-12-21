package conversation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerconversation "github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
)

func bound(
	t *testing.T,
	provider,
	sessionID,
	cause,
	previous string,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindSessionBound, "", "", session.Bound{
		Provider: provider, SessionID: sessionID, Cause: cause, Previous: previous,
	})
	require.NoError(t, err)
	return r
}

func lost(
	t *testing.T,
	provider,
	sessionID string,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(ledgerrow.KindSessionLost, "", "", session.Lost{Provider: provider, SessionID: sessionID, Reason: "refused"})
	require.NoError(t, err)
	return r
}

func TestConversationBook_ConversationPerProvider(t *testing.T) {
	var b ledgerconversation.Book
	b.Bind(bound(t, "p1", "S1", session.CauseAssigned, ""))
	b.Bind(bound(t, "p2", "X1", session.CauseAnnounced, ""))
	b.Lose(lost(t, "p1", "S1"))
	b.Bind(bound(t, "p1", "S2", session.CauseFresh, "S1"))

	p1, ok := b.Of("p1")
	require.True(t, ok)
	assert.Equal(t, "S2", p1.SessionID)
	assert.Equal(t, ledgerconversation.Bound, p1.State)
	p2, ok := b.Of("p2")
	require.True(t, ok)
	assert.Equal(t, "X1", p2.SessionID)
	assert.Equal(t, ledgerconversation.Bound, p2.State)
	_, ok = b.Of("p3")
	assert.False(t, ok, "a provider the chat never ran has no conversation")

	var sessions []string
	var states []ledgerconversation.State
	for _, c := range b.All() {
		sessions = append(sessions, c.SessionID)
		states = append(states, c.State)
	}
	assert.Equal(t, []string{"S1", "X1", "S2"}, sessions)
	assert.Equal(t, []ledgerconversation.State{ledgerconversation.Lost, ledgerconversation.Bound, ledgerconversation.Bound}, states)
}

func TestConversationBook_AConversationHasTurnedOnceMarkedTurned(t *testing.T) {
	var b ledgerconversation.Book
	b.Bind(bound(t, "p1", "S1", session.CauseAssigned, ""))
	b.Bind(bound(t, "p2", "X1", session.CauseAnnounced, ""))
	b.MarkTurned("p1", "S1")
	b.MarkTurned("p1", "")
	b.MarkTurned("p9", "none")
	b.Bind(bound(t, "p1", "S2", session.CauseAnnounced, "S1"))
	b.Bind(bound(t, "p1", "S1", session.CauseAnnounced, "S2"))

	p1, _ := b.Of("p1")
	assert.True(t, p1.Turned, "a session keeps having turned when the chat returns to it")
	p2, _ := b.Of("p2")
	assert.False(t, p2.Turned, "a turn names its own conversation only")
	assert.False(t, b.All()[2].Turned, "S2 was bound but never turned")
}

func TestConversationBook_ASessionLossOnlyLosesTheBoundSession(t *testing.T) {
	var b ledgerconversation.Book
	b.Bind(bound(t, "p1", "S1", session.CauseAssigned, ""))
	b.Bind(bound(t, "p1", "S2", session.CauseAnnounced, "S1"))
	b.Lose(lost(t, "p1", "S1"))
	b.Lose(lost(t, "p9", "S1"))
	b.Bind(bound(t, "p1", "S1", session.CauseAnnounced, "S2"))

	current, ok := b.Of("p1")
	require.True(t, ok)
	assert.Equal(t, ledgerconversation.Bound, current.State, "a refusal of a session the chat moved off is late")
	assert.Equal(t, "S1", current.SessionID, "returning to an earlier session rebinds it")
	got := b.All()
	require.Len(t, got, 2, "a session is listed once, where it was first bound")
	assert.Equal(t, ledgerconversation.Unbound, got[1].State, "the session the chat moved off is no longer bound")

	clone := b.Clone()
	b.Lose(lost(t, "p1", "S1"))
	again, _ := clone.Of("p1")
	assert.Equal(t, ledgerconversation.Bound, again.State, "a clone must not see rows applied to its original")
}

func TestConversationBook_ItKeepsTheOrderedServerNamesItWasBoundWith(t *testing.T) {
	servers := []string{"crw", "crw_b", "crw_a"}
	r, err := ledgerrow.NewRow(ledgerrow.KindSessionBound, "", "", session.Bound{
		Provider: "p1", SessionID: "S1", Cause: session.CauseAnnounced, RelayID: "R1", MCPServers: servers,
	})
	require.NoError(t, err)
	var b ledgerconversation.Book
	b.Bind(r)

	c, ok := b.Of("p1")
	require.True(t, ok)
	assert.Equal(t, servers, c.MCPServers)
	c.MCPServers[0] = "changed"
	again, _ := b.Of("p1")
	assert.Equal(t, servers, again.MCPServers, "a caller cannot change the stored list")
}

func TestConversationBook_ARowFromBeforeServerNamesReadsAsEmpty(t *testing.T) {
	old := ledgerrow.Row{Kind: ledgerrow.KindSessionBound, Seq: 1, Body: []byte(`{"provider":"p1","sessionId":"S1","cause":"assigned","relayId":"R1"}`)}
	var b ledgerconversation.Book

	b.Bind(old)

	c, ok := b.Of("p1")
	require.True(t, ok)
	assert.Equal(t, "R1", c.RelayID)
	assert.Empty(t, c.MCPServers)
}

func TestConversationBook_ClearedAtIsWhenTheConversationWasLastCleared(t *testing.T) {
	var b ledgerconversation.Book
	cleared := bound(t, "p1", "S1", session.CauseCleared, "")
	cleared.At = cleared.At.Add(5)

	b.Bind(bound(t, "p1", "S0", session.CauseAssigned, ""))
	assert.True(t, b.ClearedAt().IsZero())
	b.Bind(cleared)

	assert.Equal(t, cleared.At, b.ClearedAt())
}
