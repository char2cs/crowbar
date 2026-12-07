package transcript_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestConversationState_Next(t *testing.T) {
	states := []transcript.ConversationState{transcript.ConversationUnbound, transcript.ConversationBound, transcript.ConversationLost}
	allowed := map[transcript.ConversationState][]transcript.ConversationState{
		transcript.ConversationUnbound: {transcript.ConversationBound},
		transcript.ConversationBound:   {transcript.ConversationLost, transcript.ConversationBound},
		transcript.ConversationLost:    {transcript.ConversationBound},
	}
	for _, from := range states {
		assertConversationEdges(t, from, states, allowed[from])
	}
}

func assertConversationEdges(
	t *testing.T,
	from transcript.ConversationState,
	states []transcript.ConversationState,
	allowed []transcript.ConversationState,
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
	rows []transcript.Row,
) (out []string) {
	t.Helper()
	out = make([]string, 0, len(rows))
	for _, r := range rows {
		require.NoError(t, transcript.Check(transcript.State{}, r))
		switch r.Kind {
		case transcript.KindSessionBound:
			b, err := transcript.DecodeBody[transcript.SessionBound](r)
			require.NoError(t, err)
			out = append(out, strings.Join(strings.Fields("bound "+b.SessionID+" "+b.Cause+" after "+b.Previous+" "+b.From), " "))
		case transcript.KindMarker:
			m, err := transcript.DecodeBody[transcript.Marker](r)
			require.NoError(t, err)
			out = append(out, "marker "+m.Kind+" "+m.Detail)
		case transcript.KindSessionLost:
			b, err := transcript.DecodeBody[transcript.SessionLost](r)
			require.NoError(t, err)
			out = append(out, strings.TrimSpace("session_lost "+b.MovedTo))
		case transcript.KindUserMessage, transcript.KindTurnStarted, transcript.KindPromptSettled,
			transcript.KindRunnerStarted, transcript.KindRunnerExited, transcript.KindTurnEnded, transcript.KindTurnFailed,
			transcript.KindAssistantText, transcript.KindReasoning, transcript.KindToolCall, transcript.KindAsk,
			transcript.KindAskResolved, transcript.KindSubagent, transcript.KindPlan, transcript.KindMove, transcript.KindShell:
			out = append(out, string(r.Kind))
		}
	}
	return out
}

func TestAssign_IsFreshOnlyAfterALoss(t *testing.T) {
	first, err := transcript.Assign(transcript.State{}, "p1", "S1")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S1 assigned after"}, decodeRows(t, []transcript.Row{first}))

	st := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, ""), lostS1(t, "p1")))
	again, err := transcript.Assign(st, "p1", "S2")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S2 fresh after S1"}, decodeRows(t, []transcript.Row{again}))

	again.Seq = 3
	st.Apply(again)
	c, _ := st.Conversation("p1")
	assert.Equal(t, transcript.CauseFresh, c.Cause, "the conversation remembers it replaced a lost one")

	stillFresh, err := transcript.Assign(st, "p1", "S3")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S3 fresh after S2"}, decodeRows(t, []transcript.Row{stillFresh}),
		"a fresh session that never turned is replaced by another fresh one")

	unturned := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, "")))
	replaced, err := transcript.Assign(unturned, "p1", "S2")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S2 assigned after S1"}, decodeRows(t, []transcript.Row{replaced}))
}

func TestAnnounce_DecidesBetweenNothingABindingAChangeAndAConflict(t *testing.T) {
	boundS1 := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, "")))
	turnedS1 := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, ""), turnedOn(t, "p1", "S1")))
	lostS1 := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, ""), lostS1(t, "p1")))
	cases := []struct {
		name  string
		st    transcript.State
		id    string
		owner string
		want  []string
	}{
		{"the bound session", boundS1, "S1", "c2", []string{}},
		{"an unbound chat", transcript.State{}, "S1", "", []string{"bound S1 announced after"}},
		{"a lost chat", lostS1, "S2", "", []string{"bound S2 announced after S1"}},
		{"a binding that never turned", boundS1, "S2", "", []string{"bound S2 announced after S1"}},
		{"a change", turnedS1, "S2", "", []string{"bound S2 announced after S1", "marker session_changed S2"}},
		{"another chat's session, from a conversation", turnedS1, "S2", "c2", []string{"marker session_conflict S2"}},
		{"another chat's session, from a binding that never turned", boundS1, "S2", "c2", []string{"bound S2 moved after S1 c2"}},
		{"another chat's session, from a lost chat", lostS1, "S2", "c2", []string{"bound S2 moved after S1 c2"}},
		{"another chat's session, from an unbound chat", transcript.State{}, "S2", "c2", []string{"bound S2 moved after c2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := transcript.Announce(tc.st, "p1", tc.id, tc.owner, "", nil)
			require.NoError(t, err)
			assert.Equal(t, tc.want, decodeRows(t, rows))
		})
	}
}

func TestLose_LosesTheBoundSessionAndSettlesItsCarriersPrompt(t *testing.T) {
	carried := row(t, transcript.KindUserMessage, "T1", transcript.UserMessage{
		RequestID: "r1", Text: "a", Origin: transcript.OriginCrowbar, Delivery: transcript.DeliveryRestart, RunnerID: "run-1",
	})
	st := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, ""), carried))

	rows, err := transcript.Lose(st, "p1", "S1", "No conversation found", "run-1")
	require.NoError(t, err)
	require.Equal(t, []string{"session_lost", "prompt_settled"}, decodeRows(t, rows))
	settled, err := transcript.DecodeBody[transcript.PromptSettled](rows[1])
	require.NoError(t, err)
	assert.Equal(t, transcript.PromptSettled{RequestID: "r1", Reason: transcript.ReasonSessionLost}, settled)

	for _, rows := range [][]transcript.Row{
		mustLose(t, st, "p1", "S0"),
		mustLose(t, transcript.State{}, "p1", "S1"),
		mustLose(t, transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, ""), lostS1(t, "p1"))), "p1", "S1"),
	} {
		assert.Empty(t, rows, "only the bound session can be lost")
	}
}

func TestMoveAway_LosesOnlyTheBoundSessionToTheChatThatTookIt(t *testing.T) {
	carried := row(t, transcript.KindUserMessage, "T1", transcript.UserMessage{
		RequestID: "r1", Text: "a", Origin: transcript.OriginCrowbar, Delivery: transcript.DeliveryRestart, RunnerID: "run-1",
	})
	st := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, ""), turnedOn(t, "p1", "S1"), carried))

	rows, err := transcript.MoveAway(st, "p1", "S1", "c2", "run-1")
	require.NoError(t, err)
	assert.Equal(t, []string{"session_lost c2", "prompt_settled"}, decodeRows(t, rows))
	for i := range rows {
		rows[i].Seq = st.Head() + int64(i) + 1
		st.Apply(rows[i])
	}
	c, _ := st.Conversation("p1")
	assert.Equal(t, transcript.ConversationLost, c.State, "the chat shows the session lost")

	past := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, ""), bound(t, "p1", "S2", transcript.CauseAnnounced, "S1")))
	rows, err = transcript.MoveAway(past, "p1", "S1", "c2", "run-1")
	require.NoError(t, err)
	assert.Empty(t, rows, "a session the chat already left is only history there")
}

func mustLose(
	t *testing.T,
	st transcript.State,
	provider,
	session string,
) []transcript.Row {
	t.Helper()
	rows, err := transcript.Lose(st, provider, session, "refused", "run-1")
	require.NoError(t, err)
	return rows
}

func TestAnnounce_ABindingCarriesTheRelayIdOfTheSessionItBinds(t *testing.T) {
	rows, err := transcript.Announce(transcript.State{}, "p1", "S1", "", "R1", []string{"crw", "crw_b"})
	require.NoError(t, err)
	body, err := transcript.DecodeBody[transcript.SessionBound](rows[0])
	require.NoError(t, err)
	assert.Equal(t, "R1", body.RelayID)
	assert.Equal(t, []string{"crw", "crw_b"}, body.MCPServers)

	moved, err := transcript.Announce(transcript.State{}, "p1", "S2", "c2", "R2", []string{"crw"})
	require.NoError(t, err)
	body, err = transcript.DecodeBody[transcript.SessionBound](moved[0])
	require.NoError(t, err)
	assert.Equal(t, transcript.CauseMoved, body.Cause)
	assert.Equal(t, "R2", body.RelayID, "the relay id the holder bound moves with the session")
	assert.Equal(t, []string{"crw"}, body.MCPServers)

	cleared, err := transcript.AnnounceCleared(transcript.State{}, "p1", "S3")
	require.NoError(t, err)
	body, err = transcript.DecodeBody[transcript.SessionBound](cleared[0])
	require.NoError(t, err)
	assert.Empty(t, body.MCPServers)
	assert.Empty(t, body.RelayID, "a cleared conversation starts over with no identity of its own")
}

func TestRelayConversation_OnlyABoundBindingHoldsItsRelayId(t *testing.T) {
	relayBound := func(
		session,
		relay string,
	) transcript.Row {
		return row(t, transcript.KindSessionBound, "", transcript.SessionBound{
			Provider: "p1", SessionID: session, Cause: transcript.CauseAnnounced, RelayID: relay,
		})
	}
	st := transcript.Fold("c1", sequenced(t, relayBound("S1", "R1")))

	c, ok := st.RelayConversation("R1")
	require.True(t, ok)
	assert.Equal(t, "S1", c.SessionID)
	_, ok = st.RelayConversation("R-other")
	assert.False(t, ok, "another binding's id is nobody's here")
	_, ok = st.RelayConversation("")
	assert.False(t, ok, "a binding with no relay id answers no empty id")

	lost := transcript.Fold("c1", sequenced(t, relayBound("S1", "R1"), lostS1(t, "p1")))
	_, ok = lost.RelayConversation("R1")
	assert.False(t, ok, "a lost session's relay id resolves to nothing")

	replaced := transcript.Fold("c1", sequenced(t, relayBound("S1", "R1"), relayBound("S2", "R2")))
	_, ok = replaced.RelayConversation("R1")
	assert.False(t, ok, "a replaced binding's relay id resolves to nothing")
	_, ok = replaced.RelayConversation("R2")
	assert.True(t, ok)
}

func TestCheck_RefusesASessionRowWithoutItsIdentity(t *testing.T) {
	for name, r := range map[string]transcript.Row{
		"bound without a session": bound(t, "p1", "", transcript.CauseAssigned, ""),
		"bound without a cause":   bound(t, "p1", "S1", "", ""),
		"moved from nowhere":      bound(t, "p1", "S1", transcript.CauseMoved, ""),
		"lost without a provider": lostS1(t, ""),
		"an undecodable binding":  {Kind: transcript.KindSessionBound, Body: []byte("{")},
	} {
		assert.ErrorIs(t, transcript.Check(transcript.State{}, r), transcript.ErrMalformedRow, name)
	}
}

func TestConversation_ItKeepsTheOrderedServerNamesItWasBoundWith(t *testing.T) {
	servers := []string{"crw", "crw_b", "crw_a"}
	st := transcript.Fold("c1", sequenced(t, row(t, transcript.KindSessionBound, "", transcript.SessionBound{
		Provider: "p1", SessionID: "S1", Cause: transcript.CauseAnnounced, RelayID: "R1", MCPServers: servers,
	})))

	c, ok := st.Conversation("p1")
	require.True(t, ok)
	assert.Equal(t, servers, c.MCPServers)
	c.MCPServers[0] = "changed"
	again, _ := st.RelayConversation("R1")
	assert.Equal(t, servers, again.MCPServers, "a caller cannot change the stored list")
}

func TestConversation_ARowFromBeforeServerNamesReadsAsEmpty(t *testing.T) {
	old := transcript.Row{Kind: transcript.KindSessionBound, Seq: 1, Body: []byte(`{"provider":"p1","sessionId":"S1","cause":"assigned","relayId":"R1"}`)}
	st := transcript.Fold("c1", []transcript.Row{old})

	c, ok := st.Conversation("p1")
	require.True(t, ok)
	assert.Equal(t, "R1", c.RelayID)
	assert.Empty(t, c.MCPServers)
}
