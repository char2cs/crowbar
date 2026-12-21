package ledger_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func subagent(
	t *testing.T,
	scope,
	phase string,
) ledger.Row {
	t.Helper()
	return scoped(t, ledger.KindSubagent, "T1", scope, ledger.SubagentBody{Phase: phase, Type: "explorer"})
}

func spawned(
	t *testing.T,
	scope,
	phase,
	toolID string,
) ledger.Row {
	t.Helper()
	return scoped(t, ledger.KindSubagent, "T1", scope, ledger.SubagentBody{Phase: phase, SpawnToolID: toolID})
}

func TestSubagentStatus_Next(t *testing.T) {
	allowed := map[ledger.SubagentStatus][]ledger.SubagentStatus{
		ledger.SubagentStarting: {ledger.SubagentRunning, ledger.SubagentFailed, ledger.SubagentAbandoned, ledger.SubagentInterrupted},
		ledger.SubagentRunning:  {ledger.SubagentDone, ledger.SubagentFailed, ledger.SubagentInterrupted},
		ledger.SubagentDone:     {ledger.SubagentRunning}, ledger.SubagentFailed: {ledger.SubagentRunning},
		ledger.SubagentInterrupted: {ledger.SubagentRunning},
	}
	all := []ledger.SubagentStatus{
		ledger.SubagentStarting, ledger.SubagentRunning, ledger.SubagentDone, ledger.SubagentFailed,
		ledger.SubagentInterrupted, ledger.SubagentAbandoned,
	}
	for _, from := range all {
		assertSubagentEdges(t, from, all, allowed[from])
	}
}

func assertSubagentEdges(
	t *testing.T,
	from ledger.SubagentStatus,
	all,
	allowed []ledger.SubagentStatus,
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
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		spawned(t, "", ledger.SubagentStart, "tool-1"),
		spawned(t, "A", ledger.SubagentBound, "tool-1"),
		ended(t, "T1"),
	))

	require.True(t, st.Busy(), "a running subagent keeps the chat busy past its turn")
	a, ok := st.SubagentOf("A")
	require.True(t, ok)
	assert.Equal(t, "tool-1", a.SpawnToolID)
	assert.Equal(t, "T1", a.TurnID)
	assert.False(t, st.ScopeWaits("A"), "what it asks after the end is no longer waited on")

	stop := scoped(t, ledger.KindSubagent, "T1", "A", ledger.SubagentBody{
		Phase: ledger.SubagentStop, Result: "found it", Usage: &ledger.SubagentUsage{Tokens: 9, ToolUses: 2},
	})
	stop.Seq = 5
	st.Apply(stop)
	assert.False(t, st.Busy())
	a, _ = st.SubagentOf("A")
	assert.Equal(t, ledger.SubagentDone, a.Status)
	assert.Equal(t, "found it", a.Result)
	assert.Equal(t, ledger.SubagentUsage{Tokens: 9, ToolUses: 2}, a.Usage)
}

func forgottenAgent(t *testing.T) ledger.State {
	t.Helper()
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		spawned(t, "", ledger.SubagentStart, "tool-1"),
		spawned(t, "A", ledger.SubagentBound, "tool-1"),
		ended(t, "T1"), turnStart(t, "T2"), ended(t, "T2"), turnStart(t, "T3"),
	))
	_, kept := st.SubagentOf("A")
	require.True(t, kept, "precondition: a running subagent outlives its turn's keys")
	return st
}

func applyNext(
	st *ledger.State,
	r ledger.Row,
) {
	r.Seq = st.Head() + 1
	st.Apply(r)
}

func endOf(
	t *testing.T,
	phase,
	status,
	result string,
) ledger.Row {
	t.Helper()
	return scoped(t, ledger.KindSubagent, "T1", "A", ledger.SubagentBody{Phase: phase, Status: status, Result: result})
}

func TestFold_ASubagentOfAForgottenTurnGoesOnceSettled(t *testing.T) {
	for name, end := range map[string]ledger.Row{
		"stopped with its result": endOf(t, ledger.SubagentStop, "", "found it"),
		"failed":                  endOf(t, ledger.SubagentStop, string(ledger.SubagentFailed), ""),
		"interrupted":             endOf(t, ledger.SubagentStop, string(ledger.SubagentInterrupted), ""),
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
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), spawned(t, "", ledger.SubagentStart, "tool-1"),
		ended(t, "T1"), turnStart(t, "T2"), ended(t, "T2"), turnStart(t, "T3"),
	))

	_, kept := st.SpawnedBy("tool-1")
	assert.False(t, kept)
}

func TestFold_AForgottenTurnsSubagentWaitsForItsHandBack(t *testing.T) {
	st := forgottenAgent(t)

	applyNext(&st, endOf(t, ledger.SubagentStop, "", ""))

	a, kept := st.SubagentOf("A")
	require.True(t, kept, "its hand-back is still to come")
	assert.Equal(t, ledger.SubagentDone, a.Status)
	assert.Equal(t, "tool-1", a.SpawnToolID)

	applyNext(&st, endOf(t, ledger.SubagentResult, "", "found"))

	_, kept = st.SubagentOf("A")
	assert.False(t, kept, "the hand-back settled it")
}

func TestFold_AnUnboundSubagentIsAbandonedWhenItsTurnEnds(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), spawned(t, "", ledger.SubagentStart, "tool-1"),
	))
	require.True(t, st.Busy())
	starting, ok := st.SpawnedBy("tool-1")
	require.True(t, ok)
	assert.Equal(t, ledger.SubagentStarting, starting.Status)

	st.Apply(ledger.Row{Seq: 3, Kind: ledger.KindTurnEnded, TurnID: "T1", Body: ended(t, "T1").Body})

	assert.False(t, st.Busy(), "nothing bound it, so nothing keeps the chat busy")
	gone, _ := st.SpawnedBy("tool-1")
	assert.Equal(t, ledger.SubagentAbandoned, gone.Status)
}

func TestFold_StopInterruptsEveryLiveSubagent(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		spawned(t, "", ledger.SubagentStart, "tool-1"),
		spawned(t, "", ledger.SubagentStart, "tool-2"),
		spawned(t, "A", ledger.SubagentBound, "tool-1"),
	))

	rows, err := ledger.Stop(st, "", "")
	require.NoError(t, err)
	for i, r := range rows {
		r.Seq = st.Head() + int64(i) + 1
		st.Apply(r)
	}

	assert.False(t, st.Busy())
	a, _ := st.SubagentOf("A")
	unbound, _ := st.SpawnedBy("tool-2")
	assert.Equal(t, ledger.SubagentInterrupted, a.Status)
	assert.Equal(t, ledger.SubagentInterrupted, unbound.Status)
}

func TestFold_ARunnersExitInterruptsItsSubagents(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), subagent(t, "A", ledger.SubagentStart), ended(t, "T1"),
		row(t, ledger.KindRunnerExited, "", ledger.RunnerExited{RunnerID: "run-1", Reason: "exited"}),
	))

	assert.False(t, st.Busy())
	assert.False(t, st.ScopeWaits("A"))
	assert.True(t, st.ScopeOpen("A"), "its late reports still reach it")
}

func TestFold_ASubagentThatAnnouncesItselfFirstTakesItsCallOnTheBind(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		scoped(t, ledger.KindSubagent, "T1", "", ledger.SubagentBody{Phase: ledger.SubagentStart, SpawnToolID: "tool-1", Title: "Read a.txt"}),
		subagent(t, "A", ledger.SubagentStart),
		spawned(t, "A", ledger.SubagentBound, "tool-1"),
	))

	all := st.Subagents()
	require.Len(t, all, 1, "the call and the announcement are one subagent")
	assert.Equal(t, ledger.Subagent{
		Scope: "A", SpawnToolID: "tool-1", Type: "explorer", Title: "Read a.txt", Status: ledger.SubagentRunning,
		TurnID: "T1", StartedAt: all[0].StartedAt, Seq: 2,
	}, stripped(all[0]))
}

func stripped(a ledger.Subagent) ledger.Subagent {
	return ledger.Subagent{
		Scope: a.Scope, SpawnToolID: a.SpawnToolID, Type: a.Type, Title: a.Title, Result: a.Result, Status: a.Status,
		TurnID: a.TurnID, StartedAt: a.StartedAt, EndedAt: a.EndedAt, Usage: a.Usage, Seq: a.Seq,
	}
}

func TestState_AScopeATurnEndOutlivedIsNotWaitedOn(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t, turnStart(t, "T1"), subagent(t, "A", ledger.SubagentStart), ended(t, "T1")))

	assert.False(t, st.ScopeWaits("A"), "a turn's end leaves nothing it ran to wait on")
	assert.True(t, st.ScopeOpen("A"), "while its own reports still reach it")

	st.Apply(ledger.Row{
		Seq: 4, Kind: ledger.KindSubagent, TurnID: "T1", Scope: "B",
		Body: subagent(t, "B", ledger.SubagentStart).Body,
	})
	assert.True(t, st.ScopeWaits("B"), "one opened after the end outlives it, as a delegated agent does")
}

func TestState_AStoppedScopeIsNeverReopened(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), subagent(t, "A", ledger.SubagentStart), subagent(t, "A", ledger.SubagentStop),
		subagent(t, "A", ledger.SubagentStart),
	))

	assert.False(t, st.ScopeOpen("A"))
	a, _ := st.SubagentOf("A")
	assert.Equal(t, ledger.SubagentDone, a.Status)
}

func TestState_AResumedScopeRunsAgainAndTakesItsNextResult(t *testing.T) {
	stop := func(result string) ledger.Row {
		return scoped(t, ledger.KindSubagent, "T1", "A", ledger.SubagentBody{Phase: ledger.SubagentStop, Result: result})
	}
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), subagent(t, "A", ledger.SubagentStart), stop("pong"), subagent(t, "A", ledger.SubagentResume),
	))

	assert.True(t, st.ScopeOpen("A"))
	a, _ := st.SubagentOf("A")
	assert.Equal(t, ledger.SubagentRunning, a.Status)
	assert.Empty(t, a.Result, "its last run's result is not this one's")

	st.Apply(ledger.Row{Seq: 5, Kind: ledger.KindSubagent, TurnID: "T1", Scope: "A", Body: stop("bye").Body})
	a, _ = st.SubagentOf("A")
	assert.Equal(t, ledger.SubagentDone, a.Status)
	assert.Equal(t, "bye", a.Result)
	require.ErrorIs(t, ledger.Check(ledger.State{}, spawned(t, "", ledger.SubagentResume, "tool-1")), ledger.ErrMalformedRow,
		"a resume names the scope it resumes")
}

func TestCheck_ASubagentRowNeedsItsScopeOrItsCall(t *testing.T) {
	require.NoError(t, ledger.Check(ledger.State{}, subagent(t, "A", ledger.SubagentStart)))
	require.NoError(t, ledger.Check(ledger.State{}, spawned(t, "", ledger.SubagentStart, "tool-1")))
	require.ErrorIs(t, ledger.Check(ledger.State{}, subagent(t, "", ledger.SubagentStart)), ledger.ErrMalformedRow)
	require.ErrorIs(t, ledger.Check(ledger.State{}, subagent(t, "A", "paused")), ledger.ErrMalformedRow)
	require.ErrorIs(t, ledger.Check(ledger.State{}, spawned(t, "", ledger.SubagentBound, "tool-1")), ledger.ErrMalformedRow,
		"a bind names the scope it binds")
	plan := row(t, ledger.KindPlan, "T1", ledger.Plan{Op: ledger.PlanReplace, Items: []ledger.PlanItem{{Text: "x"}}})
	require.NoError(t, ledger.Check(ledger.State{}, plan))
	require.ErrorIs(t, ledger.Check(ledger.State{}, row(t, ledger.KindPlan, "T1", ledger.Plan{})), ledger.ErrMalformedRow)
}

func TestStopping(t *testing.T) {
	tests := []struct {
		name string
		st   ledger.State
		want []string
	}{
		{"an idle thread", ledger.Fold("c1", nil), nil},
		{
			"a running turn without subagents",
			ledger.Fold("c1", sequenced(t, turnStart(t, "T1"))),
			nil,
		},
		{
			"a running subagent",
			ledger.Fold("c1", sequenced(t,
				turnStart(t, "T1"),
				spawned(t, "", ledger.SubagentStart, "tool-1"),
				spawned(t, "A", ledger.SubagentBound, "tool-1"),
			)),
			[]string{"tool-1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := ledger.Stopping(tt.st)

			require.NoError(t, err)
			assert.Equal(t, tt.want, interruptedToolIDs(t, rows))
		})
	}
}

func interruptedToolIDs(
	t *testing.T,
	rows []ledger.Row,
) (
	ids []string,
) {
	t.Helper()
	for _, row := range rows {
		body, err := ledger.DecodeBody[ledger.SubagentBody](row)
		require.NoError(t, err)
		assert.Equal(t, ledger.SubagentStop, body.Phase)
		assert.Equal(t, string(ledger.SubagentInterrupted), body.Status)
		ids = append(ids, body.SpawnToolID)
	}
	return ids
}
