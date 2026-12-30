package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
)

func mustLose(
	t *testing.T,
	st ledger.State,
	provider,
	sessionID string,
) []ledgerrow.Row {
	t.Helper()
	rows, err := ledger.Lose(st, provider, sessionID, "refused", "run-1")
	require.NoError(t, err)
	return rows
}

func TestAssign_IsFreshOnlyAfterALoss(t *testing.T) {
	first, err := ledger.Assign(ledger.State{}, "p1", "S1")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S1 assigned after"}, decodeRows(t, []ledgerrow.Row{first}))

	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, ""), lostS1(t, "p1")))
	again, err := ledger.Assign(st, "p1", "S2")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S2 fresh after S1"}, decodeRows(t, []ledgerrow.Row{again}))

	again.Seq = 3
	st.Apply(again)
	c, _ := st.Conversation("p1")
	assert.Equal(t, session.CauseFresh, c.Cause, "the conversation remembers it replaced a lost one")

	stillFresh, err := ledger.Assign(st, "p1", "S3")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S3 fresh after S2"}, decodeRows(t, []ledgerrow.Row{stillFresh}),
		"a fresh session that never turned is replaced by another fresh one")

	unturned := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, "")))
	replaced, err := ledger.Assign(unturned, "p1", "S2")
	require.NoError(t, err)
	assert.Equal(t, []string{"bound S2 assigned after S1"}, decodeRows(t, []ledgerrow.Row{replaced}))
}

func TestAnnounce_DecidesBetweenNothingABindingAChangeAndAConflict(t *testing.T) {
	boundS1 := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, "")))
	turnedS1 := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, ""), turnedOn(t, "p1", "S1")))
	lostS1 := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, ""), lostS1(t, "p1")))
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
	carried := row(t, ledgerrow.KindUserMessage, "T1", prompt.UserMessage{
		RequestID: "r1", Text: "a", Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryRestart, RunnerID: "run-1",
	})
	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, ""), carried))

	rows, err := ledger.Lose(st, "p1", "S1", "No conversation found", "run-1")
	require.NoError(t, err)
	require.Equal(t, []string{"session_lost", "prompt_settled"}, decodeRows(t, rows))
	settled, err := ledgerrow.DecodeBody[prompt.Settled](rows[1])
	require.NoError(t, err)
	assert.Equal(t, prompt.Settled{RequestID: "r1", Reason: prompt.ReasonSessionLost}, settled)

	for _, rows := range [][]ledgerrow.Row{
		mustLose(t, st, "p1", "S0"),
		mustLose(t, ledger.State{}, "p1", "S1"),
		mustLose(t, ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, ""), lostS1(t, "p1"))), "p1", "S1"),
	} {
		assert.Empty(t, rows, "only the bound session can be lost")
	}
}

func TestMoveAway_LosesOnlyTheBoundSessionToTheChatThatTookIt(t *testing.T) {
	carried := row(t, ledgerrow.KindUserMessage, "T1", prompt.UserMessage{
		RequestID: "r1", Text: "a", Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryRestart, RunnerID: "run-1",
	})
	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, ""), turnedOn(t, "p1", "S1"), carried))

	rows, err := ledger.MoveAway(st, "p1", "S1", "c2", "run-1")
	require.NoError(t, err)
	assert.Equal(t, []string{"session_lost c2", "prompt_settled"}, decodeRows(t, rows))
	for i := range rows {
		rows[i].Seq = st.Head() + int64(i) + 1
		st.Apply(rows[i])
	}
	c, _ := st.Conversation("p1")
	assert.Equal(t, conversation.Lost, c.State, "the chat shows the session lost")

	past := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, ""), bound(t, "p1", "S2", session.CauseAnnounced, "S1")))
	rows, err = ledger.MoveAway(past, "p1", "S1", "c2", "run-1")
	require.NoError(t, err)
	assert.Empty(t, rows, "a session the chat already left is only history there")
}

func TestAnnounce_ABindingCarriesTheRelayIdOfTheSessionItBinds(t *testing.T) {
	rows, err := ledger.Announce(ledger.State{}, "p1", "S1", "", "R1", []string{"crw", "crw_b"})
	require.NoError(t, err)
	body, err := ledgerrow.DecodeBody[session.Bound](rows[0])
	require.NoError(t, err)
	assert.Equal(t, "R1", body.RelayID)
	assert.Equal(t, []string{"crw", "crw_b"}, body.MCPServers)

	moved, err := ledger.Announce(ledger.State{}, "p1", "S2", "c2", "R2", []string{"crw"})
	require.NoError(t, err)
	body, err = ledgerrow.DecodeBody[session.Bound](moved[0])
	require.NoError(t, err)
	assert.Equal(t, session.CauseMoved, body.Cause)
	assert.Equal(t, "R2", body.RelayID, "the relay id the holder bound moves with the session")
	assert.Equal(t, []string{"crw"}, body.MCPServers)

	cleared, err := ledger.AnnounceCleared(ledger.State{}, "p1", "S3")
	require.NoError(t, err)
	body, err = ledgerrow.DecodeBody[session.Bound](cleared[0])
	require.NoError(t, err)
	assert.Empty(t, body.MCPServers)
	assert.Empty(t, body.RelayID, "a cleared conversation starts over with no identity of its own")
}
