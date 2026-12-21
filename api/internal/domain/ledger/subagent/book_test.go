package subagent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func scoped[B any](
	t *testing.T,
	kind ledgerrow.Kind,
	turnID,
	scope string,
	body B,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(kind, turnID, scope, body)
	require.NoError(t, err)
	return r
}

func fold(
	t *testing.T,
	rows ...ledgerrow.Row,
) (b subagent.Book) {
	t.Helper()
	for i, r := range rows {
		r.Seq = int64(i + 1)
		b.Apply(r)
	}
	return b
}

func turnStart(
	t *testing.T,
	turnID string,
) ledgerrow.Row {
	t.Helper()
	return scoped(t, ledgerrow.KindTurnStarted, turnID, "", ledgerturn.Started{RunnerID: "run-1"})
}

func ended(
	t *testing.T,
	turnID string,
) ledgerrow.Row {
	t.Helper()
	return scoped(t, ledgerrow.KindTurnEnded, turnID, "", ledgerturn.Ended{Status: "done", RunnerID: "run-1"})
}

func announced(
	t *testing.T,
	scope,
	phase string,
) ledgerrow.Row {
	t.Helper()
	return scoped(t, ledgerrow.KindSubagent, "T1", scope, subagent.Body{Phase: phase, Type: "explorer"})
}

func spawned(
	t *testing.T,
	scope,
	phase,
	toolID string,
) ledgerrow.Row {
	t.Helper()
	return scoped(t, ledgerrow.KindSubagent, "T1", scope, subagent.Body{Phase: phase, SpawnToolID: toolID})
}

func stripped(a subagent.Agent) subagent.Agent {
	return subagent.Agent{
		Scope: a.Scope, SpawnToolID: a.SpawnToolID, Type: a.Type, Title: a.Title, Result: a.Result, Status: a.Status,
		TurnID: a.TurnID, StartedAt: a.StartedAt, EndedAt: a.EndedAt, Usage: a.Usage, Seq: a.Seq,
	}
}

func TestBook_ASubagentOutlivesItsParentTurn(t *testing.T) {
	b := fold(t,
		turnStart(t, "T1"),
		spawned(t, "", subagent.Start, "tool-1"),
		spawned(t, "A", subagent.Bound, "tool-1"),
		ended(t, "T1"),
	)

	require.Len(t, b.Live(), 1, "a running subagent stays live past its turn")
	assert.True(t, b.Running())
	a, ok := b.Of("A")
	require.True(t, ok)
	assert.Equal(t, "tool-1", a.SpawnToolID)
	assert.Equal(t, "T1", a.TurnID)
	assert.False(t, b.Waits("A"), "what it asks after the end is no longer waited on")

	b.Apply(scoped(t, ledgerrow.KindSubagent, "T1", "A", subagent.Body{
		Phase: subagent.Stop, Result: "found it", Usage: &subagent.Usage{Tokens: 9, ToolUses: 2},
	}))
	assert.Empty(t, b.Live())
	a, _ = b.Of("A")
	assert.Equal(t, subagent.Done, a.Status)
	assert.Equal(t, "found it", a.Result)
	assert.Equal(t, subagent.Usage{Tokens: 9, ToolUses: 2}, a.Usage)
}

func TestBook_AnAbandonedSpawnGoesWithItsTurn(t *testing.T) {
	b := fold(t, turnStart(t, "T1"), spawned(t, "", subagent.Start, "tool-1"), ended(t, "T1"))

	abandoned, kept := b.Spawned("tool-1")
	require.True(t, kept)
	assert.Equal(t, subagent.Abandoned, abandoned.Status)

	b.Forget("T1")

	_, kept = b.Spawned("tool-1")
	assert.False(t, kept)
}

func TestBook_AnUnboundSubagentIsAbandonedWhenItsTurnEnds(t *testing.T) {
	b := fold(t, turnStart(t, "T1"), spawned(t, "", subagent.Start, "tool-1"))
	require.Len(t, b.Live(), 1)
	starting, ok := b.Spawned("tool-1")
	require.True(t, ok)
	assert.Equal(t, subagent.Starting, starting.Status)

	b.Apply(ended(t, "T1"))

	assert.Empty(t, b.Live(), "nothing bound it, so nothing keeps the chat busy")
	gone, _ := b.Spawned("tool-1")
	assert.Equal(t, subagent.Abandoned, gone.Status)
}

func TestBook_ARunnersExitInterruptsItsSubagents(t *testing.T) {
	b := fold(t,
		turnStart(t, "T1"), announced(t, "A", subagent.Start), ended(t, "T1"),
		scoped(t, ledgerrow.KindRunnerExited, "", "", runner.Exited{RunnerID: "run-1", Reason: "exited"}),
	)

	assert.Empty(t, b.Live())
	assert.False(t, b.Waits("A"))
	assert.True(t, b.Open("A"), "its late reports still reach it")
}

func TestBook_ASubagentThatAnnouncesItselfFirstTakesItsCallOnTheBind(t *testing.T) {
	b := fold(t,
		turnStart(t, "T1"),
		scoped(t, ledgerrow.KindSubagent, "T1", "", subagent.Body{Phase: subagent.Start, SpawnToolID: "tool-1", Title: "Read a.txt"}),
		announced(t, "A", subagent.Start),
		spawned(t, "A", subagent.Bound, "tool-1"),
	)

	all := b.Live()
	require.Len(t, all, 1, "the call and the announcement are one subagent")
	assert.Equal(t, subagent.Agent{
		Scope: "A", SpawnToolID: "tool-1", Type: "explorer", Title: "Read a.txt", Status: subagent.Running,
		TurnID: "T1", StartedAt: all[0].StartedAt, Seq: 2,
	}, stripped(all[0]))
}

func TestBook_AScopeATurnEndOutlivedIsNotWaitedOn(t *testing.T) {
	b := fold(t, turnStart(t, "T1"), announced(t, "A", subagent.Start), ended(t, "T1"))

	assert.False(t, b.Waits("A"), "a turn's end leaves nothing it ran to wait on")
	assert.True(t, b.Open("A"), "while its own reports still reach it")

	b.Apply(announced(t, "B", subagent.Start))
	assert.True(t, b.Waits("B"), "one opened after the end outlives it, as a delegated agent does")
}

func TestBook_AStoppedScopeIsNeverReopened(t *testing.T) {
	b := fold(t,
		turnStart(t, "T1"), announced(t, "A", subagent.Start), announced(t, "A", subagent.Stop),
		announced(t, "A", subagent.Start),
	)

	assert.False(t, b.Open("A"))
	a, _ := b.Of("A")
	assert.Equal(t, subagent.Done, a.Status)
}

func TestBook_AResumedScopeRunsAgainAndTakesItsNextResult(t *testing.T) {
	stop := func(result string) ledgerrow.Row {
		return scoped(t, ledgerrow.KindSubagent, "T1", "A", subagent.Body{Phase: subagent.Stop, Result: result})
	}
	b := fold(t,
		turnStart(t, "T1"), announced(t, "A", subagent.Start), stop("pong"), announced(t, "A", subagent.Resume),
	)

	assert.True(t, b.Open("A"))
	a, _ := b.Of("A")
	assert.Equal(t, subagent.Running, a.Status)
	assert.Empty(t, a.Result, "its last run's result is not this one's")

	b.Apply(stop("bye"))
	a, _ = b.Of("A")
	assert.Equal(t, subagent.Done, a.Status)
	assert.Equal(t, "bye", a.Result)
}

func TestBook_ScopeTurnNamesTheTurnThatOpenedIt(t *testing.T) {
	b := fold(t, turnStart(t, "T1"), announced(t, "A", subagent.Start))

	id, ok := b.TurnOf("A")
	assert.True(t, ok)
	assert.Equal(t, "T1", id)
	_, ok = b.TurnOf("")
	assert.False(t, ok)
}

func TestBook_CloneIsIndependentOfTheOriginal(t *testing.T) {
	b := fold(t, turnStart(t, "T1"), announced(t, "A", subagent.Start))
	clone := b.Clone()

	b.Apply(announced(t, "A", subagent.Stop))

	a, _ := clone.Of("A")
	assert.Equal(t, subagent.Running, a.Status)
}
