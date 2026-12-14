package ledger_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func turnStarted(
	t *testing.T,
	turnID,
	runnerID string,
) ledger.Row {
	t.Helper()
	return row(t, ledger.KindTurnStarted, turnID, ledger.TurnStarted{RunnerID: runnerID})
}

func turnEnded(
	t *testing.T,
	turnID string,
	body ledger.TurnEnded,
) ledger.Row {
	t.Helper()
	return row(t, ledger.KindTurnEnded, turnID, body)
}

func TestTurnStatus_Next(t *testing.T) {
	all := []ledger.TurnStatus{
		ledger.TurnStatusPending, ledger.TurnStatusRunning, ledger.TurnStatusDone, ledger.TurnStatusFailed, ledger.TurnStatusInterrupted,
	}
	allowed := map[ledger.TurnStatus][]ledger.TurnStatus{
		ledger.TurnStatusPending: {ledger.TurnStatusRunning},
		ledger.TurnStatusRunning: {ledger.TurnStatusDone, ledger.TurnStatusFailed, ledger.TurnStatusInterrupted},
	}
	for _, from := range all {
		assertTurnEdges(t, from, all, allowed[from])
	}
}

func assertTurnEdges(
	t *testing.T,
	from ledger.TurnStatus,
	all []ledger.TurnStatus,
	allowed []ledger.TurnStatus,
) {
	t.Helper()
	for _, to := range all {
		got, ok := from.Next(to)
		if slices.Contains(allowed, to) {
			assert.True(t, ok, "%s → %s", from, to)
			assert.Equal(t, to, got)
			continue
		}
		assert.False(t, ok, "%s → %s", from, to)
		assert.Equal(t, from, got, "a refused transition stays where it was")
	}
}

func TestFold_TurnLifecycle(t *testing.T) {
	rows := sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, ledger.KindTurnStarted, "T1", ledger.TurnStarted{RequestID: "r1", RunnerID: "run-1", ProviderTurnID: "p1"}),
	)
	st := ledger.Fold("c1", rows)
	running, ok := st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, ledger.Turn{
		ID: "T1", ProviderTurnID: "p1", RunnerID: "run-1", RequestID: "r1",
		Status: ledger.TurnStatusRunning, StartedAt: rows[1].At,
	}, running)
	assert.True(t, st.Busy())
	assert.True(t, st.HasOpenWork(), "a running turn is unfinished work")

	ended := turnEnded(t, "T1", ledger.TurnEnded{Status: "done"})
	ended.Seq = 3
	st.Apply(ended)
	_, ok = st.RunningTurn()
	assert.False(t, ok)
	assert.False(t, st.Busy())
	assert.False(t, st.HasOpenWork())

	late := turnEnded(t, "T1", ledger.TurnEnded{Status: "interrupted", Reason: ledger.ReasonStopped})
	late.Seq = 4
	before := st.Clone()
	st.Apply(late)
	assert.Equal(t, before.Busy(), st.Busy(), "a late close changes nothing")
	_, ok = st.RunningTurn()
	assert.False(t, ok)

	for i, r := range sequenced(t,
		turnStarted(t, "T2", "run-1"),
		row(t, ledger.KindTurnFailed, "T2", ledger.TurnFailed{Reason: "usage_limit", Detail: "limit reached"}),
	) {
		r.Seq = int64(5 + i)
		st.Apply(r)
	}
	_, ok = st.RunningTurn()
	assert.False(t, ok, "T2 failed")
	assert.False(t, st.Busy())
}

func TestFold_ACloseOfAnotherTurnKeepsTheRunningOne(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		turnEnded(t, "T9", ledger.TurnEnded{Status: "done"}),
		row(t, ledger.KindTurnFailed, "T9", ledger.TurnFailed{Reason: "overloaded"}),
		turnEnded(t, "T1", ledger.TurnEnded{Status: "running"}),
		turnEnded(t, "T1", ledger.TurnEnded{Status: "failed"}),
	))
	running, ok := st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, "T1", running.ID)
	assert.Equal(t, ledger.TurnStatusRunning, running.Status)

	st = ledger.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		func() ledger.Row {
			r, err := ledger.NewRow(ledger.KindTurnEnded, "T1", "sub-1", ledger.TurnEnded{Status: "done"})
			require.NoError(t, err)
			return r
		}(),
	))
	_, ok = st.RunningTurn()
	assert.True(t, ok, "a subagent scope's close is not the main turn's")
}

func TestFold_ATurnStartedOverAnOpenTurnIsLate(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		crowbarPrompt(t, "r2", "b", "T2"),
		row(t, ledger.KindTurnStarted, "T2", ledger.TurnStarted{RequestID: "r2", RunnerID: "run-1"}),
	))
	running, ok := st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, "T1", running.ID)
	assert.Len(t, st.PendingPrompts(), 1, "a refused start delivers nothing")

	st = ledger.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		turnEnded(t, "T1", ledger.TurnEnded{Status: "done"}),
		turnStarted(t, "T1", "run-1"),
	))
	_, ok = st.RunningTurn()
	assert.False(t, ok, "a closed turn never reopens")
}

func TestEndTurnOf_ATurnClosesOnce(t *testing.T) {
	running := ledger.Fold("c1", sequenced(t,
		started(t, "r1"),
		row(t, ledger.KindTurnStarted, "T1", ledger.TurnStarted{RunnerID: "r1", ProviderTurnID: "p1"}),
	))
	turnID, rows, closes, err := ledger.EndTurnOf(running, "r1", "p1", ledger.TurnEnded{Status: "done", Effort: "high"})
	require.NoError(t, err)
	assert.True(t, closes)
	assert.Equal(t, "T1", turnID)
	require.Len(t, rows, 1)
	assert.Equal(t, "T1", rows[0].TurnID)
	body, err := ledger.DecodeBody[ledger.TurnEnded](rows[0])
	require.NoError(t, err)
	assert.Equal(t, ledger.TurnEnded{Status: "done", RunnerID: "r1", Effort: "high"}, body)

	for name, by := range map[string][2]string{
		"another runner's end":       {"r0", ""},
		"an end naming another turn": {"r1", "p0"},
	} {
		turnID, rows, closes, err := ledger.EndTurnOf(running, by[0], by[1], ledger.TurnEnded{Status: "done"})
		require.NoError(t, err, name)
		assert.False(t, closes, name)
		assert.NotEqual(t, "T1", turnID, "%s never names the running turn", name)
		require.Len(t, rows, 1, name)
		require.NoError(t, ledger.Check(running, rows[0]), name)
		after := running.Clone()
		rows[0].Seq = 9
		after.Apply(rows[0])
		_, still := after.RunningTurn()
		assert.True(t, still, name)
	}

	closed := running.Clone()
	end := turnEnded(t, "T1", ledger.TurnEnded{Status: "done", RunnerID: "r1"})
	end.Seq = 3
	closed.Apply(end)
	for name, providerTurnID := range map[string]string{"its idle": "", "its own end, again": "p1"} {
		turnID, rows, closes, err = ledger.EndTurnOf(closed, "r1", providerTurnID,
			ledger.TurnEnded{Status: "interrupted", Effort: "low"})
		require.NoError(t, err, name)
		assert.False(t, closes, name)
		assert.Equal(t, "T1", turnID, "%s names the closed turn it is about", name)
		assert.Empty(t, rows, "%s closes it no second time", name)
	}

	r, closes, fresh, err := ledger.FailTurnOf(ledger.Fold("c1", nil), "r1", "", ledger.TurnFailed{Reason: "overloaded"})
	require.NoError(t, err)
	assert.False(t, closes)
	assert.True(t, fresh, "no turn to name: the failure is of one the chat never saw")
	require.NoError(t, ledger.Check(ledger.State{}, r), "a late failure with no turn to name gets one")

	r, closes, fresh, err = ledger.FailTurnOf(running, "r1", "p1", ledger.TurnFailed{Reason: "overloaded"})
	require.NoError(t, err)
	assert.True(t, closes)
	assert.False(t, fresh)
	assert.Equal(t, "T1", r.TurnID)
}

func TestEndTurnOf_APastRunnersLateEndNamesItsOwnTurn(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		started(t, "r1"), turnStarted(t, "T1", "r1"), turnEnded(t, "T1", ledger.TurnEnded{Status: "done", RunnerID: "r1"}),
		started(t, "r2"), turnStarted(t, "T2", "r2"),
	))

	turnID, rows, closes, err := ledger.EndTurnOf(st, "r1", "", ledger.TurnEnded{Status: "done"})

	require.NoError(t, err)
	assert.False(t, closes)
	assert.Equal(t, "T1", turnID)
	assert.Empty(t, rows)
}

func TestEndTurn_ClosesOnlyARunningTurn(t *testing.T) {
	idle := ledger.Fold("c1", nil)
	rows, err := ledger.EndTurn(idle, ledger.TurnStatusDone, ledger.ReasonProviderIdle)
	require.NoError(t, err)
	assert.Empty(t, rows)

	st := ledger.Fold("c1", sequenced(t, turnStarted(t, "T1", "run-1")))
	rows, err = ledger.EndTurn(st, ledger.TurnStatusInterrupted, ledger.ReasonStopped)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, ledger.KindTurnEnded, rows[0].Kind)
	assert.Equal(t, "T1", rows[0].TurnID)
	body, err := ledger.DecodeBody[ledger.TurnEnded](rows[0])
	require.NoError(t, err)
	assert.Equal(t, ledger.TurnEnded{Status: "interrupted", Reason: "stopped", RunnerID: "run-1"}, body)

	r, closes, _, err := ledger.FailTurnOf(st, "run-1", "", ledger.TurnFailed{Reason: "usage_limit", Detail: "limit reached"})
	require.NoError(t, err)
	assert.True(t, closes)
	failed, err := ledger.DecodeBody[ledger.TurnFailed](r)
	require.NoError(t, err)
	assert.Equal(t, ledger.TurnFailed{Reason: "usage_limit", Detail: "limit reached"}, failed)
	assert.Equal(t, "T1", r.TurnID)
}

func TestTurn_NamesAnEventOnlyWhenNeitherIDDisagrees(t *testing.T) {
	named := ledger.Turn{ProviderTurnID: "A"}
	assert.True(t, named.Names("A"))
	assert.True(t, named.Names(""), "an event with no turn id is about the running turn")
	assert.False(t, named.Names("B"), "a stop naming another turn is late")
	assert.True(t, ledger.Turn{}.Names("B"), "a turn started without an id matches any")
}

func TestFold_ASessionPersistedAtTurnEndTurnsOnlyWhenItsTurnIsDone(t *testing.T) {
	onEnd := func(turnID string) ledger.Row {
		return row(t, ledger.KindTurnStarted, turnID, ledger.TurnStarted{
			RunnerID: "run-1", Provider: "p1", SessionID: "S1", Persists: ledger.PersistsTurnEnd,
		})
	}
	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, ""), onEnd("T1")))
	c, _ := st.Conversation("p1")
	assert.False(t, c.Turned, "the turn has not completed")

	failed := ledger.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", ledger.CauseAssigned, ""), onEnd("T1"),
		turnEnded(t, "T1", ledger.TurnEnded{Status: "interrupted", Reason: ledger.ReasonStopped}),
		onEnd("T2"),
		row(t, ledger.KindTurnFailed, "T2", ledger.TurnFailed{Reason: "overloaded"}),
	))
	c, _ = failed.Conversation("p1")
	assert.False(t, c.Turned, "an interrupted or failed turn never completed")

	done := ledger.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", ledger.CauseAssigned, ""), onEnd("T1"),
		turnEnded(t, "T1", ledger.TurnEnded{Status: "done"}),
	))
	c, _ = done.Conversation("p1")
	assert.True(t, c.Turned)

	onStart := ledger.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", ledger.CauseAssigned, ""),
		row(t, ledger.KindTurnStarted, "T1", ledger.TurnStarted{
			RunnerID: "run-1", Provider: "p1", SessionID: "S1", Persists: ledger.PersistsTurnStart,
		}),
	))
	c, _ = onStart.Conversation("p1")
	assert.True(t, c.Turned)
}

func TestCheck_TurnEndRowsNameTheirTurn(t *testing.T) {
	for name, r := range map[string]ledger.Row{
		"ended without a turn":    turnEnded(t, "", ledger.TurnEnded{Status: "done"}),
		"ended without a status":  turnEnded(t, "T1", ledger.TurnEnded{}),
		"ended as failed":         turnEnded(t, "T1", ledger.TurnEnded{Status: "failed"}),
		"failed without a turn":   row(t, ledger.KindTurnFailed, "", ledger.TurnFailed{Reason: "overloaded"}),
		"failed without a reason": row(t, ledger.KindTurnFailed, "T1", ledger.TurnFailed{}),
	} {
		require.ErrorIs(t, ledger.Check(ledger.State{}, r), ledger.ErrMalformedRow, name)
	}
	require.NoError(t, ledger.Check(ledger.State{}, turnEnded(t, "T1", ledger.TurnEnded{Status: "interrupted"})))
	require.NoError(t, ledger.Check(ledger.State{}, row(t, ledger.KindTurnFailed, "T1", ledger.TurnFailed{Reason: "x"})))
	assert.NotPanics(t, func() {
		var st ledger.State
		st.Apply(ledger.Row{Seq: 1, Kind: ledger.KindTurnEnded, Body: []byte("{")})
		st.Apply(ledger.Row{Seq: 2, Kind: ledger.KindTurnFailed, Body: []byte("{")})
	})
}

func TestExit_EndsTheTurnItsRunnerWasOn(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t, started(t, "r1"), turnStarted(t, "T1", "r1")))

	rows, err := ledger.Exit(st, ledger.RunnerExited{RunnerID: "r1", Reason: "exited"}, ledger.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, []ledger.Kind{ledger.KindTurnEnded, ledger.KindRunnerExited}, []ledger.Kind{rows[0].Kind, rows[1].Kind})
	body, err := ledger.DecodeBody[ledger.TurnEnded](rows[0])
	require.NoError(t, err)
	assert.Equal(t, ledger.TurnEnded{Status: "interrupted", Reason: ledger.ReasonRunnerExited, RunnerID: "r1"}, body)
	for i := range rows {
		rows[i].Seq = int64(3 + i)
		st.Apply(rows[i])
	}
	assert.False(t, st.Busy())

	other := ledger.Fold("c1", sequenced(t, started(t, "r2"), turnStarted(t, "T1", "r2")))
	rows, err = ledger.Exit(other, ledger.RunnerExited{RunnerID: "r1", Reason: "exited"}, ledger.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 1, "a late exit closes no turn")
}

func TestStop_InterruptsTheTurnAndSettlesEveryPendingPrompt(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, ledger.KindTurnStarted, "T1", ledger.TurnStarted{RequestID: "r1", RunnerID: "run-1"}),
		crowbarPrompt(t, "r2", "b", "T2"),
	))
	rows, err := ledger.Stop(st, "+x", "")
	require.NoError(t, err)
	require.Len(t, rows, 2)
	ended, err := ledger.DecodeBody[ledger.TurnEnded](rows[0])
	require.NoError(t, err)
	assert.Equal(t, ledger.TurnEnded{Status: "interrupted", Reason: "stopped", RunnerID: "run-1", Diff: "+x"}, ended,
		"the stop keeps the turn's diff so far")
	assert.Equal(t, []ledger.PromptSettled{{RequestID: "r2", Reason: "stopped"}}, settled(t, rows[1:]))

	rows, err = ledger.Stop(ledger.Fold("c1", nil), "", "")
	require.NoError(t, err)
	assert.Empty(t, rows, "an idle chat has nothing to stop")
}

func TestStop_KeepsThePromptsTheInterruptedCLIHolds(t *testing.T) {
	typed := func(
		requestID,
		carrier string,
	) ledger.Row {
		return row(t, ledger.KindUserMessage, "T-"+requestID, ledger.UserMessage{
			RequestID: requestID, Text: requestID, Origin: ledger.OriginCrowbar, Delivery: ledger.DeliveryType, RunnerID: carrier,
		})
	}
	st := ledger.Fold("c1", sequenced(t,
		started(t, "run-1"),
		row(t, ledger.KindTurnStarted, "T1", ledger.TurnStarted{RunnerID: "run-1"}),
		typed("held", "run-1"),
		typed("elsewhere", "run-0"),
		crowbarPrompt(t, "relaunch", "c", "T3"),
	))

	rows, err := ledger.Stop(st, "", "run-1")

	require.NoError(t, err)
	assert.Equal(t, []ledger.PromptSettled{{RequestID: "elsewhere", Reason: "stopped"}, {RequestID: "relaunch", Reason: "stopped"}},
		settled(t, rows[1:]), "the interrupted CLI's own queue decides what it runs")
}

func TestLeave_AndExitCloseTheTurnOnce(t *testing.T) {
	base := func() ledger.State {
		return ledger.Fold("c1", sequenced(t,
			started(t, "r1"),
			crowbarPrompt(t, "p1", "a", "T1"),
			row(t, ledger.KindUserMessage, "T2", ledger.UserMessage{
				RequestID: "p2", Text: "b", Origin: ledger.OriginCrowbar, RunnerID: "r1",
			}),
			row(t, ledger.KindTurnStarted, "T1", ledger.TurnStarted{RequestID: "p1", RunnerID: "r1"}),
		))
	}
	apply := func(
		st *ledger.State,
		rows []ledger.Row,
	) {
		for _, r := range rows {
			r.Seq = st.Head() + 1
			st.Apply(r)
		}
	}
	kinds := func(rows []ledger.Row) (out []ledger.Kind) {
		out = make([]ledger.Kind, 0, len(rows))
		for _, r := range rows {
			out = append(out, r.Kind)
		}
		return out
	}

	st := base()
	left, err := ledger.Leave(st, "r1", nil)
	require.NoError(t, err)
	assert.Equal(t, []ledger.Kind{ledger.KindTurnEnded, ledger.KindPromptSettled}, kinds(left))
	apply(&st, left)
	exit, err := ledger.Exit(st, ledger.RunnerExited{RunnerID: "r1", Reason: "exited"}, ledger.ReasonRunnerExited)
	require.NoError(t, err)
	assert.Equal(t, []ledger.Kind{ledger.KindRunnerExited}, kinds(exit))

	st = base()
	exit, err = ledger.Exit(st, ledger.RunnerExited{RunnerID: "r1", Reason: "exited"}, ledger.ReasonRunnerExited)
	require.NoError(t, err)
	apply(&st, exit)
	left, err = ledger.Leave(st, "r1", nil)
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestLeave_ACarriedCommandRanInTheCLI(t *testing.T) {
	carried := func(
		id,
		text string,
	) ledger.Row {
		return row(t, ledger.KindUserMessage, "", ledger.UserMessage{
			RequestID: id, Text: text, Origin: ledger.OriginCrowbar, Delivery: ledger.DeliveryRestart, RunnerID: "run-1",
		})
	}
	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledger.CauseAssigned, ""),
		carried("r1", "/clear"), carried("r2", "hello")))

	rows, err := ledger.Leave(st, "run-1", func(text string) bool { return strings.HasPrefix(text, "/") })
	require.NoError(t, err)

	got := map[string]ledger.PromptSettled{}
	for _, r := range rows {
		body, err := ledger.DecodeBody[ledger.PromptSettled](r)
		require.NoError(t, err)
		got[body.RequestID] = body
	}
	assert.Equal(t, ledger.PromptSettled{RequestID: "r1", Consumed: true, Reason: ledger.ReasonProviderBuiltin}, got["r1"])
	assert.Equal(t, ledger.PromptSettled{RequestID: "r2", Reason: ledger.ReasonNotAcknowledged}, got["r2"])
}

func TestExit_ClosesTheHeldAsksOfItsRunnerAsProceeded(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		started(t, "r1"), turnStarted(t, "T1", "r1"), ask(t, ledger.Ask{AskID: "a1", Answerable: true}),
	))

	rows, err := ledger.Exit(st, ledger.RunnerExited{RunnerID: "r1", Reason: "exited"}, ledger.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 3)
	assert.Equal(t,
		[]ledger.Kind{ledger.KindAskResolved, ledger.KindTurnEnded, ledger.KindRunnerExited},
		[]ledger.Kind{rows[0].Kind, rows[1].Kind, rows[2].Kind})
	body, err := ledger.DecodeBody[ledger.AskResolved](rows[0])
	require.NoError(t, err)
	assert.Equal(t, ledger.AskResolved{AskID: "a1", Resolution: ledger.ResolutionProceeded}, body)

	other := ledger.Fold("c1", sequenced(t,
		started(t, "r2"), turnStarted(t, "T1", "r2"), ask(t, ledger.Ask{AskID: "a1", Answerable: true}),
	))
	rows, err = ledger.Exit(other, ledger.RunnerExited{RunnerID: "r1", Reason: "exited"}, ledger.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 1, "a late exit closes no ask of another runner")
}
