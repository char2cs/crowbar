package transcript_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func subagent(
	t *testing.T,
	scope,
	phase string,
) transcript.Row {
	t.Helper()
	return scoped(t, transcript.KindSubagent, "T1", scope, transcript.SubagentBody{Phase: phase, Type: "explorer"})
}

func spawned(
	t *testing.T,
	scope,
	phase,
	toolID string,
) transcript.Row {
	t.Helper()
	return scoped(t, transcript.KindSubagent, "T1", scope, transcript.SubagentBody{Phase: phase, SpawnToolID: toolID})
}

func TestSubagentStatus_Next(t *testing.T) {
	allowed := map[transcript.SubagentStatus][]transcript.SubagentStatus{
		transcript.SubagentStarting: {transcript.SubagentRunning, transcript.SubagentFailed, transcript.SubagentAbandoned, transcript.SubagentInterrupted},
		transcript.SubagentRunning:  {transcript.SubagentDone, transcript.SubagentFailed, transcript.SubagentInterrupted},
		transcript.SubagentDone:     {transcript.SubagentRunning}, transcript.SubagentFailed: {transcript.SubagentRunning},
		transcript.SubagentInterrupted: {transcript.SubagentRunning},
	}
	all := []transcript.SubagentStatus{
		transcript.SubagentStarting, transcript.SubagentRunning, transcript.SubagentDone, transcript.SubagentFailed,
		transcript.SubagentInterrupted, transcript.SubagentAbandoned,
	}
	for _, from := range all {
		assertSubagentEdges(t, from, all, allowed[from])
	}
}

func assertSubagentEdges(
	t *testing.T,
	from transcript.SubagentStatus,
	all,
	allowed []transcript.SubagentStatus,
) {
	t.Helper()
	for _, to := range all {
		got, ok := from.Next(to)
		assert.Equal(t, slices.Contains(allowed, to), ok, "%s → %s", from, to)
		if !ok {
			assert.Equal(t, from, got, "a refused move stays where it was")
		}
	}
}

func TestFold_ASubagentOutlivesItsParentTurnAndKeepsTheChatBusy(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		spawned(t, "", transcript.SubagentStart, "tool-1"),
		spawned(t, "A", transcript.SubagentBound, "tool-1"),
		ended(t, "T1"),
	))

	require.True(t, st.Busy(), "a running subagent keeps the chat busy past its turn")
	a, ok := st.SubagentOf("A")
	require.True(t, ok)
	assert.Equal(t, "tool-1", a.SpawnToolID)
	assert.Equal(t, "T1", a.TurnID)
	assert.False(t, st.ScopeWaits("A"), "what it asks after the end is no longer waited on")

	stop := scoped(t, transcript.KindSubagent, "T1", "A", transcript.SubagentBody{
		Phase: transcript.SubagentStop, Result: "found it", Usage: &transcript.SubagentUsage{Tokens: 9, ToolUses: 2},
	})
	stop.Seq = 5
	st.Apply(stop)
	assert.False(t, st.Busy())
	a, _ = st.SubagentOf("A")
	assert.Equal(t, transcript.SubagentDone, a.Status)
	assert.Equal(t, "found it", a.Result)
	assert.Equal(t, transcript.SubagentUsage{Tokens: 9, ToolUses: 2}, a.Usage)
}

func forgottenAgent(t *testing.T) transcript.State {
	t.Helper()
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		spawned(t, "", transcript.SubagentStart, "tool-1"),
		spawned(t, "A", transcript.SubagentBound, "tool-1"),
		ended(t, "T1"), turnStart(t, "T2"), ended(t, "T2"), turnStart(t, "T3"),
	))
	_, kept := st.SubagentOf("A")
	require.True(t, kept, "precondition: a running subagent outlives its turn's keys")
	return st
}

func applyNext(
	st *transcript.State,
	r transcript.Row,
) {
	r.Seq = st.Head() + 1
	st.Apply(r)
}

func endOf(
	t *testing.T,
	phase,
	status,
	result string,
) transcript.Row {
	t.Helper()
	return scoped(t, transcript.KindSubagent, "T1", "A", transcript.SubagentBody{Phase: phase, Status: status, Result: result})
}

func TestFold_ASubagentOfAForgottenTurnGoesOnceSettled(t *testing.T) {
	for name, end := range map[string]transcript.Row{
		"stopped with its result": endOf(t, transcript.SubagentStop, "", "found it"),
		"failed":                  endOf(t, transcript.SubagentStop, string(transcript.SubagentFailed), ""),
		"interrupted":             endOf(t, transcript.SubagentStop, string(transcript.SubagentInterrupted), ""),
	} {
		t.Run(name, func(t *testing.T) {
			st := forgottenAgent(t)

			applyNext(&st, end)

			_, kept := st.SubagentOf("A")
			assert.False(t, kept, "its turn was forgotten and nothing more will name it")
		})
	}
}

func TestFold_AnAbandonedSpawnGoesWithItsTurn(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"), spawned(t, "", transcript.SubagentStart, "tool-1"),
		ended(t, "T1"), turnStart(t, "T2"), ended(t, "T2"), turnStart(t, "T3"),
	))

	_, kept := st.SpawnedBy("tool-1")
	assert.False(t, kept)
}

func TestFold_AForgottenTurnsSubagentWaitsForItsHandBack(t *testing.T) {
	st := forgottenAgent(t)

	applyNext(&st, endOf(t, transcript.SubagentStop, "", ""))

	a, kept := st.SubagentOf("A")
	require.True(t, kept, "its hand-back is still to come")
	assert.Equal(t, transcript.SubagentDone, a.Status)
	assert.Equal(t, "tool-1", a.SpawnToolID)

	applyNext(&st, endOf(t, transcript.SubagentResult, "", "found"))

	_, kept = st.SubagentOf("A")
	assert.False(t, kept, "the hand-back settled it")
}

func TestFold_AnUnboundSubagentIsAbandonedWhenItsTurnEnds(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"), spawned(t, "", transcript.SubagentStart, "tool-1"),
	))
	require.True(t, st.Busy())
	starting, ok := st.SpawnedBy("tool-1")
	require.True(t, ok)
	assert.Equal(t, transcript.SubagentStarting, starting.Status)

	st.Apply(transcript.Row{Seq: 3, Kind: transcript.KindTurnEnded, TurnID: "T1", Body: ended(t, "T1").Body})

	assert.False(t, st.Busy(), "nothing bound it, so nothing keeps the chat busy")
	gone, _ := st.SpawnedBy("tool-1")
	assert.Equal(t, transcript.SubagentAbandoned, gone.Status)
}

func TestFold_StopInterruptsEveryLiveSubagent(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		spawned(t, "", transcript.SubagentStart, "tool-1"),
		spawned(t, "", transcript.SubagentStart, "tool-2"),
		spawned(t, "A", transcript.SubagentBound, "tool-1"),
	))

	rows, err := transcript.Stop(st, "", "")
	require.NoError(t, err)
	for i, r := range rows {
		r.Seq = st.Head() + int64(i) + 1
		st.Apply(r)
	}

	assert.False(t, st.Busy())
	a, _ := st.SubagentOf("A")
	unbound, _ := st.SpawnedBy("tool-2")
	assert.Equal(t, transcript.SubagentInterrupted, a.Status)
	assert.Equal(t, transcript.SubagentInterrupted, unbound.Status)
}

func TestFold_ARunnersExitInterruptsItsSubagents(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"), subagent(t, "A", transcript.SubagentStart), ended(t, "T1"),
		row(t, transcript.KindRunnerExited, "", transcript.RunnerExited{RunnerID: "run-1", Reason: "exited"}),
	))

	assert.False(t, st.Busy())
	assert.False(t, st.ScopeWaits("A"))
	assert.True(t, st.ScopeOpen("A"), "its late reports still reach it")
}

func TestFold_ASubagentThatAnnouncesItselfFirstTakesItsCallOnTheBind(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		scoped(t, transcript.KindSubagent, "T1", "", transcript.SubagentBody{Phase: transcript.SubagentStart, SpawnToolID: "tool-1", Title: "Read a.txt"}),
		subagent(t, "A", transcript.SubagentStart),
		spawned(t, "A", transcript.SubagentBound, "tool-1"),
	))

	all := st.Subagents()
	require.Len(t, all, 1, "the call and the announcement are one subagent")
	assert.Equal(t, transcript.Subagent{
		Scope: "A", SpawnToolID: "tool-1", Type: "explorer", Title: "Read a.txt", Status: transcript.SubagentRunning,
		TurnID: "T1", StartedAt: all[0].StartedAt, Seq: 2,
	}, stripped(all[0]))
}

func stripped(a transcript.Subagent) transcript.Subagent {
	return transcript.Subagent{
		Scope: a.Scope, SpawnToolID: a.SpawnToolID, Type: a.Type, Title: a.Title, Result: a.Result, Status: a.Status,
		TurnID: a.TurnID, StartedAt: a.StartedAt, EndedAt: a.EndedAt, Usage: a.Usage, Seq: a.Seq,
	}
}

func TestState_AScopeATurnEndOutlivedIsNotWaitedOn(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t, turnStart(t, "T1"), subagent(t, "A", transcript.SubagentStart), ended(t, "T1")))

	assert.False(t, st.ScopeWaits("A"), "a turn's end leaves nothing it ran to wait on")
	assert.True(t, st.ScopeOpen("A"), "while its own reports still reach it")

	st.Apply(transcript.Row{
		Seq: 4, Kind: transcript.KindSubagent, TurnID: "T1", Scope: "B",
		Body: subagent(t, "B", transcript.SubagentStart).Body,
	})
	assert.True(t, st.ScopeWaits("B"), "one opened after the end outlives it, as a delegated agent does")
}

func TestState_AStoppedScopeIsNeverReopened(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"), subagent(t, "A", transcript.SubagentStart), subagent(t, "A", transcript.SubagentStop),
		subagent(t, "A", transcript.SubagentStart),
	))

	assert.False(t, st.ScopeOpen("A"))
	a, _ := st.SubagentOf("A")
	assert.Equal(t, transcript.SubagentDone, a.Status)
}

func TestState_AResumedScopeRunsAgainAndTakesItsNextResult(t *testing.T) {
	stop := func(result string) transcript.Row {
		return scoped(t, transcript.KindSubagent, "T1", "A", transcript.SubagentBody{Phase: transcript.SubagentStop, Result: result})
	}
	st := transcript.Fold("c1", sequenced(t,
		turnStart(t, "T1"), subagent(t, "A", transcript.SubagentStart), stop("pong"), subagent(t, "A", transcript.SubagentResume),
	))

	assert.True(t, st.ScopeOpen("A"))
	a, _ := st.SubagentOf("A")
	assert.Equal(t, transcript.SubagentRunning, a.Status)
	assert.Empty(t, a.Result, "its last run's result is not this one's")

	st.Apply(transcript.Row{Seq: 5, Kind: transcript.KindSubagent, TurnID: "T1", Scope: "A", Body: stop("bye").Body})
	a, _ = st.SubagentOf("A")
	assert.Equal(t, transcript.SubagentDone, a.Status)
	assert.Equal(t, "bye", a.Result)
	require.ErrorIs(t, transcript.Check(transcript.State{}, spawned(t, "", transcript.SubagentResume, "tool-1")), transcript.ErrMalformedRow,
		"a resume names the scope it resumes")
}

func TestCheck_ASubagentRowNeedsItsScopeOrItsCall(t *testing.T) {
	require.NoError(t, transcript.Check(transcript.State{}, subagent(t, "A", transcript.SubagentStart)))
	require.NoError(t, transcript.Check(transcript.State{}, spawned(t, "", transcript.SubagentStart, "tool-1")))
	require.ErrorIs(t, transcript.Check(transcript.State{}, subagent(t, "", transcript.SubagentStart)), transcript.ErrMalformedRow)
	require.ErrorIs(t, transcript.Check(transcript.State{}, subagent(t, "A", "paused")), transcript.ErrMalformedRow)
	require.ErrorIs(t, transcript.Check(transcript.State{}, spawned(t, "", transcript.SubagentBound, "tool-1")), transcript.ErrMalformedRow,
		"a bind names the scope it binds")
	plan := row(t, transcript.KindPlan, "T1", transcript.Plan{Op: transcript.PlanReplace, Items: []transcript.PlanItem{{Text: "x"}}})
	require.NoError(t, transcript.Check(transcript.State{}, plan))
	require.ErrorIs(t, transcript.Check(transcript.State{}, row(t, transcript.KindPlan, "T1", transcript.Plan{})), transcript.ErrMalformedRow)
}
