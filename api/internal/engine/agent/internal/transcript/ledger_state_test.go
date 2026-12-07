package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func sequenced(
	t *testing.T,
	rows ...transcript.Row,
) []transcript.Row {
	t.Helper()
	for i := range rows {
		rows[i].ChatID = "c1"
		rows[i].Seq = int64(i + 1)
	}
	return rows
}

func row[B any](
	t *testing.T,
	kind transcript.Kind,
	turnID string,
	body B,
) transcript.Row {
	t.Helper()
	r, err := transcript.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	return r
}

func crowbarPrompt(
	t *testing.T,
	requestID,
	text,
	turnID string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindUserMessage, turnID, transcript.UserMessage{
		RequestID: requestID, Text: text, Origin: transcript.OriginCrowbar, Delivery: transcript.DeliveryRestart,
	})
}

func TestFold_PromptLifecycle(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, transcript.KindTurnStarted, "T1", transcript.TurnStarted{RequestID: "r1", RunnerID: "run-1"}),
		row(t, transcript.KindTurnEnded, "T1", transcript.TurnEnded{Status: "done"}),
		crowbarPrompt(t, "r2", "b", "T2"),
		row(t, transcript.KindPromptSettled, "", transcript.PromptSettled{RequestID: "r2", Reason: transcript.ReasonRunnerExited}),
	))

	first, ok := st.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, transcript.PromptStatusDelivered, first.Status)
	assert.Equal(t, "T1", first.TurnID)
	assert.Equal(t, "a", first.Text)

	second, ok := st.Receipt("r2")
	require.True(t, ok)
	assert.Equal(t, transcript.PromptStatusSettled, second.Status)
	assert.False(t, second.Consumed)
	assert.Equal(t, "runner_exited", second.Reason)

	assert.Empty(t, st.PendingPrompts())
	assert.False(t, st.HasOpenWork())
	assert.Equal(t, int64(5), st.Head())
	assert.Equal(t, "c1", st.ChatID)
	_, ok = st.Receipt("never-sent")
	assert.False(t, ok)
}

func TestFold_ProviderAndHarnessOriginLeaveTheCrowbarPromptPending(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, transcript.KindUserMessage, "T2", transcript.UserMessage{Text: "typed", Origin: transcript.OriginProvider}),
		row(t, transcript.KindTurnStarted, "T2", transcript.TurnStarted{RunnerID: "run-1"}),
		row(t, transcript.KindUserMessage, "T3", transcript.UserMessage{Text: "<agent-message>", Origin: transcript.OriginHarness}),
		row(t, transcript.KindTurnStarted, "T3", transcript.TurnStarted{RunnerID: "run-1"}),
	))

	pending := st.PendingPrompts()
	require.Len(t, pending, 1)
	assert.Equal(t, "r1", pending[0].RequestID)
	assert.Equal(t, transcript.PromptStatusPending, pending[0].Status)
	assert.True(t, st.HasOpenWork())
	_, ok := st.Receipt("")
	assert.False(t, ok, "a provider or harness message is no crowbar prompt")
}

func TestFold_PendingPromptsAreOldestFirst(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		crowbarPrompt(t, "r2", "b", "T2"),
		crowbarPrompt(t, "r3", "c", "T3"),
		row(t, transcript.KindTurnStarted, "T2", transcript.TurnStarted{RequestID: "r2"}),
	))

	pending := st.PendingPrompts()
	require.Len(t, pending, 2)
	assert.Equal(t, []string{"r1", "r3"}, []string{pending[0].RequestID, pending[1].RequestID})
}

func TestFold_LateRowsChangeNothing(t *testing.T) {
	rows := sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, transcript.KindTurnStarted, "T1", transcript.TurnStarted{RequestID: "r1"}),
		row(t, transcript.KindTurnStarted, "T9", transcript.TurnStarted{RequestID: "unknown"}),
		row(t, transcript.KindPromptSettled, "", transcript.PromptSettled{RequestID: "r1", Reason: transcript.ReasonRunnerExited}),
		row(t, transcript.KindPromptSettled, "", transcript.PromptSettled{RequestID: "unknown"}),
		crowbarPrompt(t, "r1", "a different text", "T5"),
	)
	st := transcript.Fold("c1", rows)

	got, ok := st.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, transcript.PromptStatusDelivered, got.Status)
	assert.Equal(t, "a", got.Text)
	assert.Equal(t, "T1", got.TurnID)
	assert.Empty(t, got.Reason)
	_, ok = st.Receipt("unknown")
	assert.False(t, ok)

	assert.NotPanics(t, func() {
		st.Apply(transcript.Row{Seq: 7, Kind: "assistant_shout"})
		st.Apply(transcript.Row{Seq: 8, Kind: transcript.KindUserMessage, Body: []byte("{")})
		st.Apply(transcript.Row{Seq: 9, Kind: transcript.KindTurnStarted, Body: []byte("{")})
		st.Apply(transcript.Row{Seq: 10, Kind: transcript.KindPromptSettled, Body: []byte("{")})
	})
	assert.Equal(t, int64(10), st.Head())
	assert.Empty(t, st.PendingPrompts())
}

func TestState_CloneIsIndependentOfTheOriginal(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t, crowbarPrompt(t, "r1", "a", "T1")))
	snapshot := st.Clone()

	st.Apply(transcript.Row{
		Seq: 2, Kind: transcript.KindTurnStarted, TurnID: "T1", Body: []byte(`{"requestId":"r1"}`),
	})

	got, ok := snapshot.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, transcript.PromptStatusPending, got.Status, "a clone must not see rows applied to its original")
	assert.Len(t, snapshot.PendingPrompts(), 1)
	assert.Equal(t, int64(1), snapshot.Head())
}

func bound(
	t *testing.T,
	provider,
	session,
	cause,
	previous string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindSessionBound, "", transcript.SessionBound{
		Provider: provider, SessionID: session, Cause: cause, Previous: previous,
	})
}

func turnedOn(
	t *testing.T,
	provider,
	session string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindTurnStarted, "T-"+session, transcript.TurnStarted{Provider: provider, SessionID: session})
}

func lostS1(
	t *testing.T,
	provider string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindSessionLost, "", transcript.SessionLost{Provider: provider, SessionID: "S1", Reason: "refused"})
}

func TestFold_ConversationPerProvider(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", transcript.CauseAssigned, ""),
		bound(t, "p2", "X1", transcript.CauseAnnounced, ""),
		lostS1(t, "p1"),
		bound(t, "p1", "S2", transcript.CauseFresh, "S1"),
	))

	p1, ok := st.Conversation("p1")
	require.True(t, ok)
	assert.Equal(t, "S2", p1.SessionID)
	assert.Equal(t, transcript.ConversationBound, p1.State)
	p2, ok := st.Conversation("p2")
	require.True(t, ok)
	assert.Equal(t, "X1", p2.SessionID)
	assert.Equal(t, transcript.ConversationBound, p2.State)
	_, ok = st.Conversation("p3")
	assert.False(t, ok, "a provider the chat never ran has no conversation")

	var sessions []string
	var states []transcript.ConversationState
	for _, c := range st.Conversations() {
		sessions = append(sessions, c.SessionID)
		states = append(states, c.State)
	}
	assert.Equal(t, []string{"S1", "X1", "S2"}, sessions)
	assert.Equal(t, []transcript.ConversationState{transcript.ConversationLost, transcript.ConversationBound, transcript.ConversationBound}, states)
}

func TestFold_AConversationHasTurnedOnceATurnStartsOnIt(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", transcript.CauseAssigned, ""),
		bound(t, "p2", "X1", transcript.CauseAnnounced, ""),
		turnedOn(t, "p1", "S1"),
		row(t, transcript.KindTurnStarted, "T-none", transcript.TurnStarted{}),
		bound(t, "p1", "S2", transcript.CauseAnnounced, "S1"),
		bound(t, "p1", "S1", transcript.CauseAnnounced, "S2"),
	))

	p1, _ := st.Conversation("p1")
	assert.True(t, p1.Turned, "a session keeps having turned when the chat returns to it")
	p2, _ := st.Conversation("p2")
	assert.False(t, p2.Turned, "a turn names its own conversation only")
	assert.False(t, st.Conversations()[2].Turned, "S2 was bound but never turned")
}

func TestFold_ASessionLossOnlyLosesTheBoundSession(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", transcript.CauseAssigned, ""),
		bound(t, "p1", "S2", transcript.CauseAnnounced, "S1"),
		lostS1(t, "p1"),
		lostS1(t, "p9"),
		bound(t, "p1", "S1", transcript.CauseAnnounced, "S2"),
	))

	current, ok := st.Conversation("p1")
	require.True(t, ok)
	assert.Equal(t, transcript.ConversationBound, current.State, "a refusal of a session the chat moved off is late")
	assert.Equal(t, "S1", current.SessionID, "returning to an earlier session rebinds it")
	got := st.Conversations()
	require.Len(t, got, 2, "a session is listed once, where it was first bound")
	assert.Equal(t, transcript.ConversationUnbound, got[1].State, "the session the chat moved off is no longer bound")

	clone := st.Clone()
	st.Apply(lostS1(t, "p1"))
	again, _ := clone.Conversation("p1")
	assert.Equal(t, transcript.ConversationBound, again.State, "a clone must not see rows applied to its original")
}

func TestState_KeysOutlastOnlyTheTwoNewestTurns(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"), toolCall(t, "", "tool-1", transcript.ToolPre, "Bash"), finalText(t, 0, "x"),
		ended(t, "T1"), turnStart(t, "T2"), ended(t, "T2"),
	))
	assert.True(t, st.HasToolPhase("", "tool-1", transcript.ToolPre), "the turn before the newest is kept")
	turn, ok := st.ProviderTurn("p-T1")
	require.True(t, ok)
	assert.Equal(t, "T1", turn)

	st.Apply(transcript.Row{Seq: 7, Kind: transcript.KindTurnStarted, TurnID: "T3", Body: turnStart(t, "T3").Body})
	assert.False(t, st.HasToolPhase("", "tool-1", transcript.ToolPre))
	assert.False(t, st.HasChunk("", "m", 0))
	_, ok = st.ProviderTurn("p-T1")
	assert.False(t, ok)
	_, ok = st.ProviderTurn("")
	assert.False(t, ok, "no id names no turn")
}
