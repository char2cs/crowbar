package transcript_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func turnStarted(
	t *testing.T,
	turnID,
	runnerID string,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindTurnStarted, turnID, transcript.TurnStarted{RunnerID: runnerID})
}

func turnEnded(
	t *testing.T,
	turnID string,
	body transcript.TurnEnded,
) transcript.Row {
	t.Helper()
	return row(t, transcript.KindTurnEnded, turnID, body)
}

func TestTurnStatus_Next(t *testing.T) {
	all := []transcript.TurnStatus{
		transcript.TurnStatusPending, transcript.TurnStatusRunning, transcript.TurnStatusDone, transcript.TurnStatusFailed, transcript.TurnStatusInterrupted,
	}
	allowed := map[transcript.TurnStatus][]transcript.TurnStatus{
		transcript.TurnStatusPending: {transcript.TurnStatusRunning},
		transcript.TurnStatusRunning: {transcript.TurnStatusDone, transcript.TurnStatusFailed, transcript.TurnStatusInterrupted},
	}
	for _, from := range all {
		assertTurnEdges(t, from, all, allowed[from])
	}
}

func assertTurnEdges(
	t *testing.T,
	from transcript.TurnStatus,
	all []transcript.TurnStatus,
	allowed []transcript.TurnStatus,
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
		row(t, transcript.KindTurnStarted, "T1", transcript.TurnStarted{RequestID: "r1", RunnerID: "run-1", ProviderTurnID: "p1"}),
	)
	st := transcript.Fold("c1", rows)
	running, ok := st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, transcript.Turn{
		ID: "T1", ProviderTurnID: "p1", RunnerID: "run-1", RequestID: "r1",
		Status: transcript.TurnStatusRunning, StartedAt: rows[1].At,
	}, running)
	assert.True(t, st.Busy())
	assert.True(t, st.HasOpenWork(), "a running turn is unfinished work")

	ended := turnEnded(t, "T1", transcript.TurnEnded{Status: "done"})
	ended.Seq = 3
	st.Apply(ended)
	_, ok = st.RunningTurn()
	assert.False(t, ok)
	assert.False(t, st.Busy())
	assert.False(t, st.HasOpenWork())

	late := turnEnded(t, "T1", transcript.TurnEnded{Status: "interrupted", Reason: transcript.ReasonStopped})
	late.Seq = 4
	before := st.Clone()
	st.Apply(late)
	assert.Equal(t, before.Busy(), st.Busy(), "a late close changes nothing")
	_, ok = st.RunningTurn()
	assert.False(t, ok)

	for i, r := range sequenced(t,
		turnStarted(t, "T2", "run-1"),
		row(t, transcript.KindTurnFailed, "T2", transcript.TurnFailed{Reason: "usage_limit", Detail: "limit reached"}),
	) {
		r.Seq = int64(5 + i)
		st.Apply(r)
	}
	_, ok = st.RunningTurn()
	assert.False(t, ok, "T2 failed")
	assert.False(t, st.Busy())
}

func TestFold_ACloseOfAnotherTurnKeepsTheRunningOne(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		turnEnded(t, "T9", transcript.TurnEnded{Status: "done"}),
		row(t, transcript.KindTurnFailed, "T9", transcript.TurnFailed{Reason: "overloaded"}),
		turnEnded(t, "T1", transcript.TurnEnded{Status: "running"}),
		turnEnded(t, "T1", transcript.TurnEnded{Status: "failed"}),
	))
	running, ok := st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, "T1", running.ID)
	assert.Equal(t, transcript.TurnStatusRunning, running.Status)

	st = transcript.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		func() transcript.Row {
			r, err := transcript.NewRow(transcript.KindTurnEnded, "T1", "sub-1", transcript.TurnEnded{Status: "done"})
			require.NoError(t, err)
			return r
		}(),
	))
	_, ok = st.RunningTurn()
	assert.True(t, ok, "a subagent scope's close is not the main turn's")
}

func TestFold_ATurnStartedOverAnOpenTurnIsLate(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		crowbarPrompt(t, "r2", "b", "T2"),
		row(t, transcript.KindTurnStarted, "T2", transcript.TurnStarted{RequestID: "r2", RunnerID: "run-1"}),
	))
	running, ok := st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, "T1", running.ID)
	assert.Len(t, st.PendingPrompts(), 1, "a refused start delivers nothing")

	st = transcript.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		turnEnded(t, "T1", transcript.TurnEnded{Status: "done"}),
		turnStarted(t, "T1", "run-1"),
	))
	_, ok = st.RunningTurn()
	assert.False(t, ok, "a closed turn never reopens")
}

func TestEndTurnOf_ATurnClosesOnce(t *testing.T) {
	running := transcript.Fold("c1", sequenced(t,
		started(t, "r1"),
		row(t, transcript.KindTurnStarted, "T1", transcript.TurnStarted{RunnerID: "r1", ProviderTurnID: "p1"}),
	))
	turnID, rows, closes, err := transcript.EndTurnOf(running, "r1", "p1", transcript.TurnEnded{Status: "done", Effort: "high"})
	require.NoError(t, err)
	assert.True(t, closes)
	assert.Equal(t, "T1", turnID)
	require.Len(t, rows, 1)
	assert.Equal(t, "T1", rows[0].TurnID)
	body, err := transcript.DecodeBody[transcript.TurnEnded](rows[0])
	require.NoError(t, err)
	assert.Equal(t, transcript.TurnEnded{Status: "done", RunnerID: "r1", Effort: "high"}, body)

	for name, by := range map[string][2]string{
		"another runner's end":       {"r0", ""},
		"an end naming another turn": {"r1", "p0"},
	} {
		turnID, rows, closes, err := transcript.EndTurnOf(running, by[0], by[1], transcript.TurnEnded{Status: "done"})
		require.NoError(t, err, name)
		assert.False(t, closes, name)
		assert.NotEqual(t, "T1", turnID, "%s never names the running turn", name)
		require.Len(t, rows, 1, name)
		require.NoError(t, transcript.Check(running, rows[0]), name)
		after := running.Clone()
		rows[0].Seq = 9
		after.Apply(rows[0])
		_, still := after.RunningTurn()
		assert.True(t, still, name)
	}

	closed := running.Clone()
	end := turnEnded(t, "T1", transcript.TurnEnded{Status: "done", RunnerID: "r1"})
	end.Seq = 3
	closed.Apply(end)
	for name, providerTurnID := range map[string]string{"its idle": "", "its own end, again": "p1"} {
		turnID, rows, closes, err = transcript.EndTurnOf(closed, "r1", providerTurnID,
			transcript.TurnEnded{Status: "interrupted", Effort: "low"})
		require.NoError(t, err, name)
		assert.False(t, closes, name)
		assert.Equal(t, "T1", turnID, "%s names the closed turn it is about", name)
		assert.Empty(t, rows, "%s closes it no second time", name)
	}

	r, closes, fresh, err := transcript.FailTurnOf(transcript.Fold("c1", nil), "r1", "", transcript.TurnFailed{Reason: "overloaded"})
	require.NoError(t, err)
	assert.False(t, closes)
	assert.True(t, fresh, "no turn to name: the failure is of one the chat never saw")
	require.NoError(t, transcript.Check(transcript.State{}, r), "a late failure with no turn to name gets one")

	r, closes, fresh, err = transcript.FailTurnOf(running, "r1", "p1", transcript.TurnFailed{Reason: "overloaded"})
	require.NoError(t, err)
	assert.True(t, closes)
	assert.False(t, fresh)
	assert.Equal(t, "T1", r.TurnID)
}

func TestEndTurnOf_APastRunnersLateEndNamesItsOwnTurn(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		started(t, "r1"), turnStarted(t, "T1", "r1"), turnEnded(t, "T1", transcript.TurnEnded{Status: "done", RunnerID: "r1"}),
		started(t, "r2"), turnStarted(t, "T2", "r2"),
	))

	turnID, rows, closes, err := transcript.EndTurnOf(st, "r1", "", transcript.TurnEnded{Status: "done"})

	require.NoError(t, err)
	assert.False(t, closes)
	assert.Equal(t, "T1", turnID)
	assert.Empty(t, rows)
}

func TestEndTurn_ClosesOnlyARunningTurn(t *testing.T) {
	idle := transcript.Fold("c1", nil)
	rows, err := transcript.EndTurn(idle, transcript.TurnStatusDone, transcript.ReasonProviderIdle)
	require.NoError(t, err)
	assert.Empty(t, rows)

	st := transcript.Fold("c1", sequenced(t, turnStarted(t, "T1", "run-1")))
	rows, err = transcript.EndTurn(st, transcript.TurnStatusInterrupted, transcript.ReasonStopped)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, transcript.KindTurnEnded, rows[0].Kind)
	assert.Equal(t, "T1", rows[0].TurnID)
	body, err := transcript.DecodeBody[transcript.TurnEnded](rows[0])
	require.NoError(t, err)
	assert.Equal(t, transcript.TurnEnded{Status: "interrupted", Reason: "stopped", RunnerID: "run-1"}, body)

	r, closes, _, err := transcript.FailTurnOf(st, "run-1", "", transcript.TurnFailed{Reason: "usage_limit", Detail: "limit reached"})
	require.NoError(t, err)
	assert.True(t, closes)
	failed, err := transcript.DecodeBody[transcript.TurnFailed](r)
	require.NoError(t, err)
	assert.Equal(t, transcript.TurnFailed{Reason: "usage_limit", Detail: "limit reached"}, failed)
	assert.Equal(t, "T1", r.TurnID)
}

func TestTurn_NamesAnEventOnlyWhenNeitherIDDisagrees(t *testing.T) {
	named := transcript.Turn{ProviderTurnID: "A"}
	assert.True(t, named.Names("A"))
	assert.True(t, named.Names(""), "an event with no turn id is about the running turn")
	assert.False(t, named.Names("B"), "a stop naming another turn is late")
	assert.True(t, transcript.Turn{}.Names("B"), "a turn started without an id matches any")
}

func TestFold_ASessionPersistedAtTurnEndTurnsOnlyWhenItsTurnIsDone(t *testing.T) {
	onEnd := func(turnID string) transcript.Row {
		return row(t, transcript.KindTurnStarted, turnID, transcript.TurnStarted{
			RunnerID: "run-1", Provider: "p1", SessionID: "S1", Persists: transcript.PersistsTurnEnd,
		})
	}
	st := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, ""), onEnd("T1")))
	c, _ := st.Conversation("p1")
	assert.False(t, c.Turned, "the turn has not completed")

	failed := transcript.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", transcript.CauseAssigned, ""), onEnd("T1"),
		turnEnded(t, "T1", transcript.TurnEnded{Status: "interrupted", Reason: transcript.ReasonStopped}),
		onEnd("T2"),
		row(t, transcript.KindTurnFailed, "T2", transcript.TurnFailed{Reason: "overloaded"}),
	))
	c, _ = failed.Conversation("p1")
	assert.False(t, c.Turned, "an interrupted or failed turn never completed")

	done := transcript.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", transcript.CauseAssigned, ""), onEnd("T1"),
		turnEnded(t, "T1", transcript.TurnEnded{Status: "done"}),
	))
	c, _ = done.Conversation("p1")
	assert.True(t, c.Turned)

	onStart := transcript.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", transcript.CauseAssigned, ""),
		row(t, transcript.KindTurnStarted, "T1", transcript.TurnStarted{
			RunnerID: "run-1", Provider: "p1", SessionID: "S1", Persists: transcript.PersistsTurnStart,
		}),
	))
	c, _ = onStart.Conversation("p1")
	assert.True(t, c.Turned)
}

func TestCheck_TurnEndRowsNameTheirTurn(t *testing.T) {
	for name, r := range map[string]transcript.Row{
		"ended without a turn":    turnEnded(t, "", transcript.TurnEnded{Status: "done"}),
		"ended without a status":  turnEnded(t, "T1", transcript.TurnEnded{}),
		"ended as failed":         turnEnded(t, "T1", transcript.TurnEnded{Status: "failed"}),
		"failed without a turn":   row(t, transcript.KindTurnFailed, "", transcript.TurnFailed{Reason: "overloaded"}),
		"failed without a reason": row(t, transcript.KindTurnFailed, "T1", transcript.TurnFailed{}),
	} {
		require.ErrorIs(t, transcript.Check(transcript.State{}, r), transcript.ErrMalformedRow, name)
	}
	require.NoError(t, transcript.Check(transcript.State{}, turnEnded(t, "T1", transcript.TurnEnded{Status: "interrupted"})))
	require.NoError(t, transcript.Check(transcript.State{}, row(t, transcript.KindTurnFailed, "T1", transcript.TurnFailed{Reason: "x"})))
	assert.NotPanics(t, func() {
		var st transcript.State
		st.Apply(transcript.Row{Seq: 1, Kind: transcript.KindTurnEnded, Body: []byte("{")})
		st.Apply(transcript.Row{Seq: 2, Kind: transcript.KindTurnFailed, Body: []byte("{")})
	})
}

func TestExit_EndsTheTurnItsRunnerWasOn(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t, started(t, "r1"), turnStarted(t, "T1", "r1")))

	rows, err := transcript.Exit(st, transcript.RunnerExited{RunnerID: "r1", Reason: "exited"}, transcript.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, []transcript.Kind{transcript.KindTurnEnded, transcript.KindRunnerExited}, []transcript.Kind{rows[0].Kind, rows[1].Kind})
	body, err := transcript.DecodeBody[transcript.TurnEnded](rows[0])
	require.NoError(t, err)
	assert.Equal(t, transcript.TurnEnded{Status: "interrupted", Reason: transcript.ReasonRunnerExited, RunnerID: "r1"}, body)
	for i := range rows {
		rows[i].Seq = int64(3 + i)
		st.Apply(rows[i])
	}
	assert.False(t, st.Busy())

	other := transcript.Fold("c1", sequenced(t, started(t, "r2"), turnStarted(t, "T1", "r2")))
	rows, err = transcript.Exit(other, transcript.RunnerExited{RunnerID: "r1", Reason: "exited"}, transcript.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 1, "a late exit closes no turn")
}

func TestStop_InterruptsTheTurnAndSettlesEveryPendingPrompt(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, transcript.KindTurnStarted, "T1", transcript.TurnStarted{RequestID: "r1", RunnerID: "run-1"}),
		crowbarPrompt(t, "r2", "b", "T2"),
	))
	rows, err := transcript.Stop(st, "+x", "")
	require.NoError(t, err)
	require.Len(t, rows, 2)
	ended, err := transcript.DecodeBody[transcript.TurnEnded](rows[0])
	require.NoError(t, err)
	assert.Equal(t, transcript.TurnEnded{Status: "interrupted", Reason: "stopped", RunnerID: "run-1", Diff: "+x"}, ended,
		"the stop keeps the turn's diff so far")
	assert.Equal(t, []transcript.PromptSettled{{RequestID: "r2", Reason: "stopped"}}, settled(t, rows[1:]))

	rows, err = transcript.Stop(transcript.Fold("c1", nil), "", "")
	require.NoError(t, err)
	assert.Empty(t, rows, "an idle chat has nothing to stop")
}

func TestStop_KeepsThePromptsTheInterruptedCLIHolds(t *testing.T) {
	typed := func(
		requestID,
		carrier string,
	) transcript.Row {
		return row(t, transcript.KindUserMessage, "T-"+requestID, transcript.UserMessage{
			RequestID: requestID, Text: requestID, Origin: transcript.OriginCrowbar, Delivery: transcript.DeliveryType, RunnerID: carrier,
		})
	}
	st := transcript.Fold("c1", sequenced(t,
		started(t, "run-1"),
		row(t, transcript.KindTurnStarted, "T1", transcript.TurnStarted{RunnerID: "run-1"}),
		typed("held", "run-1"),
		typed("elsewhere", "run-0"),
		crowbarPrompt(t, "relaunch", "c", "T3"),
	))

	rows, err := transcript.Stop(st, "", "run-1")

	require.NoError(t, err)
	assert.Equal(t, []transcript.PromptSettled{{RequestID: "elsewhere", Reason: "stopped"}, {RequestID: "relaunch", Reason: "stopped"}},
		settled(t, rows[1:]), "the interrupted CLI's own queue decides what it runs")
}

func TestLeave_AndExitCloseTheTurnOnce(t *testing.T) {
	base := func() transcript.State {
		return transcript.Fold("c1", sequenced(t,
			started(t, "r1"),
			crowbarPrompt(t, "p1", "a", "T1"),
			row(t, transcript.KindUserMessage, "T2", transcript.UserMessage{
				RequestID: "p2", Text: "b", Origin: transcript.OriginCrowbar, RunnerID: "r1",
			}),
			row(t, transcript.KindTurnStarted, "T1", transcript.TurnStarted{RequestID: "p1", RunnerID: "r1"}),
		))
	}
	apply := func(
		st *transcript.State,
		rows []transcript.Row,
	) {
		for _, r := range rows {
			r.Seq = st.Head() + 1
			st.Apply(r)
		}
	}
	kinds := func(rows []transcript.Row) (out []transcript.Kind) {
		out = make([]transcript.Kind, 0, len(rows))
		for _, r := range rows {
			out = append(out, r.Kind)
		}
		return out
	}

	st := base()
	left, err := transcript.Leave(st, "r1", nil)
	require.NoError(t, err)
	assert.Equal(t, []transcript.Kind{transcript.KindTurnEnded, transcript.KindPromptSettled}, kinds(left))
	apply(&st, left)
	exit, err := transcript.Exit(st, transcript.RunnerExited{RunnerID: "r1", Reason: "exited"}, transcript.ReasonRunnerExited)
	require.NoError(t, err)
	assert.Equal(t, []transcript.Kind{transcript.KindRunnerExited}, kinds(exit))

	st = base()
	exit, err = transcript.Exit(st, transcript.RunnerExited{RunnerID: "r1", Reason: "exited"}, transcript.ReasonRunnerExited)
	require.NoError(t, err)
	apply(&st, exit)
	left, err = transcript.Leave(st, "r1", nil)
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestLeave_ACarriedCommandRanInTheCLI(t *testing.T) {
	carried := func(
		id,
		text string,
	) transcript.Row {
		return row(t, transcript.KindUserMessage, "", transcript.UserMessage{
			RequestID: id, Text: text, Origin: transcript.OriginCrowbar, Delivery: transcript.DeliveryRestart, RunnerID: "run-1",
		})
	}
	st := transcript.Fold("c1", sequenced(t, bound(t, "p1", "S1", transcript.CauseAssigned, ""),
		carried("r1", "/clear"), carried("r2", "hello")))

	rows, err := transcript.Leave(st, "run-1", func(text string) bool { return strings.HasPrefix(text, "/") })
	require.NoError(t, err)

	got := map[string]transcript.PromptSettled{}
	for _, r := range rows {
		body, err := transcript.DecodeBody[transcript.PromptSettled](r)
		require.NoError(t, err)
		got[body.RequestID] = body
	}
	assert.Equal(t, transcript.PromptSettled{RequestID: "r1", Consumed: true, Reason: transcript.ReasonProviderBuiltin}, got["r1"])
	assert.Equal(t, transcript.PromptSettled{RequestID: "r2", Reason: transcript.ReasonNotAcknowledged}, got["r2"])
}
