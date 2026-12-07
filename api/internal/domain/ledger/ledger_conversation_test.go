package ledger_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestConversationState_Next(t *testing.T) {
	states := []ledger.ConversationState{ledger.ConversationUnbound, ledger.ConversationBound, ledger.ConversationLost}
	allowed := map[ledger.ConversationState][]ledger.ConversationState{
		ledger.ConversationUnbound: {ledger.ConversationBound},
		ledger.ConversationBound:   {ledger.ConversationLost, ledger.ConversationBound},
		ledger.ConversationLost:    {ledger.ConversationBound},
	}
	for _, from := range states {
		assertConversationEdges(t, from, states, allowed[from])
	}
}

func assertConversationEdges(
	t *testing.T,
	from ledger.ConversationState,
	states []ledger.ConversationState,
	allowed []ledger.ConversationState,
) {
	t.Helper()
	for _, to := range states {
		got, ok := from.Next(to)
		if slices.Contains(allowed, to) {
			assert.True(t, ok, "%s→%s", from, to)
			assert.Equal(t, to, got, "%s→%s", from, to)
			continue
		}
		assert.False(t, ok, "%s→%s", from, to)
		assert.Equal(t, from, got, "a refused transition stays where it was: %s→%s", from, to)
	}
}

func decodeRows(
	t *testing.T,
	rows []ledger.Row,
) (out []string) {
	t.Helper()
	out = make([]string, 0, len(rows))
	for _, r := range rows {
		require.NoError(t, ledger.Check(ledger.State{}, r))
		switch r.Kind {
		case ledger.KindSessionBound:
			b, err := ledger.DecodeBody[ledger.SessionBound](r)
			require.NoError(t, err)
			out = append(out, strings.Join(strings.Fields("bound "+b.SessionID+" "+b.Cause+" after "+b.Previous+" "+b.From), " "))
		case ledger.KindMarker:
			m, err := ledger.DecodeBody[ledger.Marker](r)
			require.NoError(t, err)
			out = append(out, "marker "+m.Kind+" "+m.Detail)
		case ledger.KindSessionLost:
			b, err := ledger.DecodeBody[ledger.SessionLost](r)
			require.NoError(t, err)
			out = append(out, strings.TrimSpace("session_lost "+b.MovedTo))
		case ledger.KindUserMessage, ledger.KindTurnStarted, ledger.KindPromptSettled,
			ledger.KindRunnerStarted, ledger.KindRunnerExited, ledger.KindTurnEnded, ledger.KindTurnFailed,
			ledger.KindAssistantText, ledger.KindReasoning, ledger.KindToolCall, ledger.KindAsk,
			ledger.KindAskResolved, ledger.KindSubagent, ledger.KindPlan, ledger.KindMove, ledger.KindShell:
			out = append(out, string(r.Kind))
		}
	}
	return out
}

func TestAssign_IsFreshOnlyAfterALoss(t *testing.T) {
	first, err := ledger.Assign(ledger.State{}, "p1", "S1")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S1 assigned after"}, decodeRows(t, []ledger.Row{first}))

	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, ""), lostS1(t, "p1")))
	again, err := ledger.Assign(st, "p1", "S2")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S2 fresh after S1"}, decodeRows(t, []ledger.Row{again}))

	again.Seq = 3
	st.Apply(again)
	c, _ := st.Conversation("p1")
	assert.Equal(t, ledger.CauseFresh, c.Cause, "the conversation remembers it replaced a lost one")

	stillFresh, err := ledger.Assign(st, "p1", "S3")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S3 fresh after S2"}, decodeRows(t, []ledger.Row{stillFresh}),
		"a fresh session that never turned is replaced by another fresh one")

	unturned := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, "")))
	replaced, err := ledger.Assign(unturned, "p1", "S2")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S2 assigned after S1"}, decodeRows(t, []ledger.Row{replaced}))
}

func TestAnnounce_DecidesBetweenNothingABindingAChangeAndAConflict(t *testing.T) {
	boundS1 := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, "")))
	turnedS1 := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, ""), turnedOn(t, "p1", "S1")))
	lostS1 := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, ""), lostS1(t, "p1")))
	cases := []struct {
		name  string
		st    ledger.State
		id    string
		owner string
		want  []string
	}{
		{"the bound session", boundS1, "S1", "c2", []string{}},
		{"an unbound chat", ledger.State{}, "S1", "", []string{"bound S1 announced after"}},
		{"a lost chat", lostS1, "S2", "", []string{"bound S2 announced after S1"}},
		{"a binding that never turned", boundS1, "S2", "", []string{"bound S2 announced after S1"}},
		{"a change", turnedS1, "S2", "", []string{"bound S2 announced after S1", "marker session_changed S2"}},
		{"another chat's session, from a conversation", turnedS1, "S2", "c2", []string{"marker session_conflict S2"}},
		{"another chat's session, from a binding that never turned", boundS1, "S2", "c2", []string{"bound S2 moved after S1 c2"}},
		{"another chat's session, from a lost chat", lostS1, "S2", "c2", []string{"bound S2 moved after S1 c2"}},
		{"another chat's session, from an unbound chat", ledger.State{}, "S2", "c2", []string{"bound S2 moved after c2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := ledger.Announce(tc.st, "p1", tc.id, tc.owner, "", nil)
			require.NoError(t, err)
			assert.Equal(t, tc.want, decodeRows(t, rows))
		})
	}
}

func TestLose_LosesTheBoundSessionAndSettlesItsCarriersPrompt(t *testing.T) {
	carried := row(t, ledger.KindUserMessage, "T1", ledger.UserMessage{
		RequestID: "r1", Text: "a", Origin: ledger.OriginCrowbar, Delivery: ledger.DeliveryRestart, RunnerID: "run-1",
	})
	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, ""), carried))

	rows, err := ledger.Lose(st, "p1", "S1", "No conversation found", "run-1")
	require.NoError(t, err)
	require.Equal(t, []string{"session_lost", "prompt_settled"}, decodeRows(t, rows))
	settled, err := ledger.DecodeBody[ledger.PromptSettled](rows[1])
	require.NoError(t, err)
	assert.Equal(t, ledger.PromptSettled{RequestID: "r1", Reason: ledger.ReasonSessionLost}, settled)

	for _, rows := range [][]ledger.Row{
		mustLose(t, st, "p1", "S0"),
		mustLose(t, ledger.State{}, "p1", "S1"),
		mustLose(t, ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, ""), lostS1(t, "p1"))), "p1", "S1"),
	} {
		assert.Empty(t, rows, "only the bound session can be lost")
	}
}

func TestMoveAway_LosesOnlyTheBoundSessionToTheChatThatTookIt(t *testing.T) {
	carried := row(t, ledger.KindUserMessage, "T1", ledger.UserMessage{
		RequestID: "r1", Text: "a", Origin: ledger.OriginCrowbar, Delivery: ledger.DeliveryRestart, RunnerID: "run-1",
	})
	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, ""), turnedOn(t, "p1", "S1"), carried))

	rows, err := ledger.MoveAway(st, "p1", "S1", "c2", "run-1")
	require.NoError(t, err)
	assert.Equal(t, []string{"session_lost c2", "prompt_settled"}, decodeRows(t, rows))
	for i := range rows {
		rows[i].Seq = st.Head() + int64(i) + 1
		st.Apply(rows[i])
	}
	c, _ := st.Conversation("p1")
	assert.Equal(t, ledger.ConversationLost, c.State, "the chat shows the session lost")

	past := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, ""), bound(t, "p1", "S2", ledger.CauseAnnounced, "S1")))
	rows, err = ledger.MoveAway(past, "p1", "S1", "c2", "run-1")
	require.NoError(t, err)
	assert.Empty(t, rows, "a session the chat already left is only history there")
}

func mustLose(
	t *testing.T,
	st ledger.State,
	provider,
	session string,
) []ledger.Row {
	t.Helper()
	rows, err := ledger.Lose(st, provider, session, "refused", "run-1")
	require.NoError(t, err)
	return rows
}

func TestAnnounce_ABindingCarriesTheRelayIdOfTheSessionItBinds(t *testing.T) {
	rows, err := ledger.Announce(ledger.State{}, "p1", "S1", "", "R1", []string{"crw", "crw_b"})
	require.NoError(t, err)
	body, err := ledger.DecodeBody[ledger.SessionBound](rows[0])
	require.NoError(t, err)
	assert.Equal(t, "R1", body.RelayID)
	assert.Equal(t, []string{"crw", "crw_b"}, body.MCPServers)

	moved, err := ledger.Announce(ledger.State{}, "p1", "S2", "c2", "R2", []string{"crw"})
	require.NoError(t, err)
	body, err = ledger.DecodeBody[ledger.SessionBound](moved[0])
	require.NoError(t, err)
	assert.Equal(t, ledger.CauseMoved, body.Cause)
	assert.Equal(t, "R2", body.RelayID, "the relay id the holder bound moves with the session")
	assert.Equal(t, []string{"crw"}, body.MCPServers)

	cleared, err := ledger.AnnounceCleared(ledger.State{}, "p1", "S3")
	require.NoError(t, err)
	body, err = ledger.DecodeBody[ledger.SessionBound](cleared[0])
	require.NoError(t, err)
	assert.Empty(t, body.MCPServers)
	assert.Empty(t, body.RelayID, "a cleared conversation starts over with no identity of its own")
}

func TestRelayConversation_OnlyABoundBindingHoldsItsRelayId(t *testing.T) {
	relayBound := func(
		session,
		relay string,
	) ledger.Row {
		return row(t, ledger.KindSessionBound, "", ledger.SessionBound{
			Provider: "p1", SessionID: session, Cause: ledger.CauseAnnounced, RelayID: relay,
		})
	}
	st := ledger.Fold("c1", sequenced(t, relayBound("S1", "R1")))

	c, ok := st.RelayConversation("R1")
	require.True(t, ok)
	assert.Equal(t, "S1", c.SessionID)
	_, ok = st.RelayConversation("R-other")
	assert.False(t, ok, "another binding's id is nobody's here")
	_, ok = st.RelayConversation("")
	assert.False(t, ok, "a binding with no relay id answers no empty id")

	lost := ledger.Fold("c1", sequenced(t, relayBound("S1", "R1"), lostS1(t, "p1")))
	_, ok = lost.RelayConversation("R1")
	assert.False(t, ok, "a lost session's relay id resolves to nothing")

	replaced := ledger.Fold("c1", sequenced(t, relayBound("S1", "R1"), relayBound("S2", "R2")))
	_, ok = replaced.RelayConversation("R1")
	assert.False(t, ok, "a replaced binding's relay id resolves to nothing")
	_, ok = replaced.RelayConversation("R2")
	assert.True(t, ok)
}

func TestCheck_RefusesASessionRowWithoutItsIdentity(t *testing.T) {
	for name, r := range map[string]ledger.Row{
		"bound without a session": bound(t, "p1", "", ledger.CauseAssigned, ""),
		"bound without a cause":   bound(t, "p1", "S1", "", ""),
		"moved from nowhere":      bound(t, "p1", "S1", ledger.CauseMoved, ""),
		"lost without a provider": lostS1(t, ""),
		"an undecodable binding":  {Kind: ledger.KindSessionBound, Body: []byte("{")},
	} {
		assert.ErrorIs(t, ledger.Check(ledger.State{}, r), ledger.ErrMalformedRow, name)
	}
}

func TestConversation_ItKeepsTheOrderedServerNamesItWasBoundWith(t *testing.T) {
	servers := []string{"crw", "crw_b", "crw_a"}
	st := ledger.Fold("c1", sequenced(t, row(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "p1", SessionID: "S1", Cause: ledger.CauseAnnounced, RelayID: "R1", MCPServers: servers,
	})))

	c, ok := st.Conversation("p1")
	require.True(t, ok)
	assert.Equal(t, servers, c.MCPServers)
	c.MCPServers[0] = "changed"
	again, _ := st.RelayConversation("R1")
	assert.Equal(t, servers, again.MCPServers, "a caller cannot change the stored list")
}

func TestConversation_ARowFromBeforeServerNamesReadsAsEmpty(t *testing.T) {
	old := ledger.Row{Kind: ledger.KindSessionBound, Seq: 1, Body: []byte(`{"provider":"p1","sessionId":"S1","cause":"assigned","relayId":"R1"}`)}
	st := ledger.Fold("c1", []ledger.Row{old})

	c, ok := st.Conversation("p1")
	require.True(t, ok)
	assert.Equal(t, "R1", c.RelayID)
	assert.Empty(t, c.MCPServers)
}
