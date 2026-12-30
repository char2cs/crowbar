package ledger_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func decodeRows(
	t *testing.T,
	rows []ledgerrow.Row,
) (out []string) {
	t.Helper()
	out = make([]string, 0, len(rows))
	for _, r := range rows {
		switch r.Kind {
		case ledgerrow.KindSessionBound:
			b, err := ledgerrow.DecodeBody[session.Bound](r)
			require.NoError(t, err)
			out = append(out, strings.Join(strings.Fields("bound "+b.SessionID+" "+b.Cause+" after "+b.Previous+" "+b.From), " "))
		case ledgerrow.KindMarker:
			m, err := ledgerrow.DecodeBody[marker.Marker](r)
			require.NoError(t, err)
			out = append(out, "marker "+m.Kind+" "+m.Detail)
		case ledgerrow.KindSessionLost:
			b, err := ledgerrow.DecodeBody[session.Lost](r)
			require.NoError(t, err)
			out = append(out, strings.TrimSpace("session_lost "+b.MovedTo))
		case ledgerrow.KindUserMessage, ledgerrow.KindTurnStarted, ledgerrow.KindPromptSettled,
			ledgerrow.KindRunnerStarted, ledgerrow.KindRunnerExited, ledgerrow.KindTurnEnded, ledgerrow.KindTurnFailed,
			ledgerrow.KindAssistantText, ledgerrow.KindReasoning, ledgerrow.KindToolCall, ledgerrow.KindAsk,
			ledgerrow.KindAskResolved, ledgerrow.KindSubagent, ledgerrow.KindPlan, ledgerrow.KindMove, ledgerrow.KindShell:
			out = append(out, string(r.Kind))
		}
	}
	return out
}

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

func TestEndTurnOf_ATurnClosesOnce(t *testing.T) {
	running := ledger.Fold("c1", sequenced(t,
		started(t, "r1"),
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RunnerID: "r1", ProviderTurnID: "p1"}),
	))
	turnID, rows, closes, err := ledger.EndTurnOf(running, "r1", "p1", turn.Ended{Status: "done", Effort: "high"})
	require.NoError(t, err)
	assert.True(t, closes)
	assert.Equal(t, "T1", turnID)
	require.Len(t, rows, 1)
	assert.Equal(t, "T1", rows[0].TurnID)
	body, err := ledgerrow.DecodeBody[turn.Ended](rows[0])
	require.NoError(t, err)
	assert.Equal(t, turn.Ended{Status: "done", RunnerID: "r1", Effort: "high"}, body)

	for name, by := range map[string][2]string{
		"another runner's end":       {"r0", ""},
		"an end naming another turn": {"r1", "p0"},
	} {
		turnID, rows, closes, err := ledger.EndTurnOf(running, by[0], by[1], turn.Ended{Status: "done"})
		require.NoError(t, err, name)
		assert.False(t, closes, name)
		assert.NotEqual(t, "T1", turnID, "%s never names the running turn", name)
		require.Len(t, rows, 1, name)
		require.NoError(t, ledger.Check(rows[0]), name)
		after := running.Clone()
		rows[0].Seq = 9
		after.Apply(rows[0])
		_, still := after.RunningTurn()
		assert.True(t, still, name)
	}

	closed := running.Clone()
	end := turnEnded(t, "T1", turn.Ended{Status: "done", RunnerID: "r1"})
	end.Seq = 3
	closed.Apply(end)
	for name, providerTurnID := range map[string]string{"its idle": "", "its own end, again": "p1"} {
		turnID, rows, closes, err = ledger.EndTurnOf(closed, "r1", providerTurnID,
			turn.Ended{Status: "interrupted", Effort: "low"})
		require.NoError(t, err, name)
		assert.False(t, closes, name)
		assert.Equal(t, "T1", turnID, "%s names the closed turn it is about", name)
		assert.Empty(t, rows, "%s closes it no second time", name)
	}

	r, closes, fresh, err := ledger.FailTurnOf(ledger.Fold("c1", nil), "r1", "", turn.Failed{Reason: "overloaded"})
	require.NoError(t, err)
	assert.False(t, closes)
	assert.True(t, fresh, "no turn to name: the failure is of one the chat never saw")
	require.NoError(t, ledger.Check(r), "a late failure with no turn to name gets one")

	r, closes, fresh, err = ledger.FailTurnOf(running, "r1", "p1", turn.Failed{Reason: "overloaded"})
	require.NoError(t, err)
	assert.True(t, closes)
	assert.False(t, fresh)
	assert.Equal(t, "T1", r.TurnID)
}

func TestEndTurnOf_APastRunnersLateEndNamesItsOwnTurn(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		started(t, "r1"), turnStarted(t, "T1", "r1"), turnEnded(t, "T1", turn.Ended{Status: "done", RunnerID: "r1"}),
		started(t, "r2"), turnStarted(t, "T2", "r2"),
	))

	turnID, rows, closes, err := ledger.EndTurnOf(st, "r1", "", turn.Ended{Status: "done"})

	require.NoError(t, err)
	assert.False(t, closes)
	assert.Equal(t, "T1", turnID)
	assert.Empty(t, rows)
}

func TestEndTurn_ClosesOnlyARunningTurn(t *testing.T) {
	idle := ledger.Fold("c1", nil)
	rows, err := ledger.EndTurn(idle, turn.StatusDone, turn.ReasonProviderIdle)
	require.NoError(t, err)
	assert.Empty(t, rows)

	st := ledger.Fold("c1", sequenced(t, turnStarted(t, "T1", "run-1")))
	rows, err = ledger.EndTurn(st, turn.StatusInterrupted, turn.ReasonStopped)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, ledgerrow.KindTurnEnded, rows[0].Kind)
	assert.Equal(t, "T1", rows[0].TurnID)
	body, err := ledgerrow.DecodeBody[turn.Ended](rows[0])
	require.NoError(t, err)
	assert.Equal(t, turn.Ended{Status: "interrupted", Reason: "stopped", RunnerID: "run-1"}, body)

	r, closes, _, err := ledger.FailTurnOf(st, "run-1", "", turn.Failed{Reason: "usage_limit", Detail: "limit reached"})
	require.NoError(t, err)
	assert.True(t, closes)
	failed, err := ledgerrow.DecodeBody[turn.Failed](r)
	require.NoError(t, err)
	assert.Equal(t, turn.Failed{Reason: "usage_limit", Detail: "limit reached"}, failed)
	assert.Equal(t, "T1", r.TurnID)
}

func TestStop_InterruptsTheTurnAndSettlesEveryPendingPrompt(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RequestID: "r1", RunnerID: "run-1"}),
		crowbarPrompt(t, "r2", "b", "T2"),
	))
	rows, err := ledger.Stop(st, "+x", "", turn.ReasonStopped)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	ended, err := ledgerrow.DecodeBody[turn.Ended](rows[0])
	require.NoError(t, err)
	assert.Equal(t, turn.Ended{Status: "interrupted", Reason: "stopped", RunnerID: "run-1", Diff: "+x"}, ended,
		"the stop keeps the turn's diff so far")
	assert.Equal(t, []prompt.Settled{{RequestID: "r2", Reason: "stopped"}}, settled(t, rows[1:]))

	rows, err = ledger.Stop(ledger.Fold("c1", nil), "", "", turn.ReasonStopped)
	require.NoError(t, err)
	assert.Empty(t, rows, "an idle chat has nothing to stop")
}

func TestStop_KeepsThePromptsTheInterruptedCLIHolds(t *testing.T) {
	typed := func(
		requestID,
		carrier string,
	) ledgerrow.Row {
		return row(t, ledgerrow.KindUserMessage, "T-"+requestID, prompt.UserMessage{
			RequestID: requestID, Text: requestID, Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryType, RunnerID: carrier,
		})
	}
	st := ledger.Fold("c1", sequenced(t,
		started(t, "run-1"),
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RunnerID: "run-1"}),
		typed("held", "run-1"),
		typed("elsewhere", "run-0"),
		crowbarPrompt(t, "relaunch", "c", "T3"),
	))

	rows, err := ledger.Stop(st, "", "run-1", turn.ReasonStopped)

	require.NoError(t, err)
	assert.Equal(t, []prompt.Settled{{RequestID: "elsewhere", Reason: "stopped"}, {RequestID: "relaunch", Reason: "stopped"}},
		settled(t, rows[1:]), "the interrupted CLI's own queue decides what it runs")
}

func TestLeave_AndExitCloseTheTurnOnce(t *testing.T) {
	base := func() ledger.State {
		return ledger.Fold("c1", sequenced(t,
			started(t, "r1"),
			crowbarPrompt(t, "p1", "a", "T1"),
			row(t, ledgerrow.KindUserMessage, "T2", prompt.UserMessage{
				RequestID: "p2", Text: "b", Origin: prompt.OriginCrowbar, RunnerID: "r1",
			}),
			row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RequestID: "p1", RunnerID: "r1"}),
		))
	}
	apply := func(
		st *ledger.State,
		rows []ledgerrow.Row,
	) {
		for _, r := range rows {
			r.Seq = st.Head() + 1
			st.Apply(r)
		}
	}
	kinds := func(rows []ledgerrow.Row) (out []ledgerrow.Kind) {
		out = make([]ledgerrow.Kind, 0, len(rows))
		for _, r := range rows {
			out = append(out, r.Kind)
		}
		return out
	}

	st := base()
	left, err := ledger.Leave(st, "r1", nil)
	require.NoError(t, err)
	assert.Equal(t, []ledgerrow.Kind{ledgerrow.KindTurnEnded, ledgerrow.KindPromptSettled}, kinds(left))
	apply(&st, left)
	exit, err := ledger.Exit(st, runner.Exited{RunnerID: "r1", Reason: "exited"}, prompt.ReasonRunnerExited)
	require.NoError(t, err)
	assert.Equal(t, []ledgerrow.Kind{ledgerrow.KindRunnerExited}, kinds(exit))

	st = base()
	exit, err = ledger.Exit(st, runner.Exited{RunnerID: "r1", Reason: "exited"}, prompt.ReasonRunnerExited)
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
	) ledgerrow.Row {
		return row(t, ledgerrow.KindUserMessage, "", prompt.UserMessage{
			RequestID: id, Text: text, Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryRestart, RunnerID: "run-1",
		})
	}
	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", session.CauseAssigned, ""),
		carried("r1", "/clear"), carried("r2", "hello")))

	rows, err := ledger.Leave(st, "run-1", func(text string) bool { return strings.HasPrefix(text, "/") })
	require.NoError(t, err)

	got := map[string]prompt.Settled{}
	for _, r := range rows {
		body, err := ledgerrow.DecodeBody[prompt.Settled](r)
		require.NoError(t, err)
		got[body.RequestID] = body
	}
	assert.Equal(t, prompt.Settled{RequestID: "r1", Consumed: true, Reason: prompt.ReasonProviderBuiltin}, got["r1"])
	assert.Equal(t, prompt.Settled{RequestID: "r2", Reason: prompt.ReasonNotAcknowledged}, got["r2"])
}

func TestExit_EndsTheTurnItsRunnerWasOn(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t, started(t, "r1"), turnStarted(t, "T1", "r1")))

	rows, err := ledger.Exit(st, runner.Exited{RunnerID: "r1", Reason: "exited"}, prompt.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, []ledgerrow.Kind{ledgerrow.KindTurnEnded, ledgerrow.KindRunnerExited}, []ledgerrow.Kind{rows[0].Kind, rows[1].Kind})
	body, err := ledgerrow.DecodeBody[turn.Ended](rows[0])
	require.NoError(t, err)
	assert.Equal(t, turn.Ended{Status: "interrupted", Reason: prompt.ReasonRunnerExited, RunnerID: "r1"}, body)
	for i := range rows {
		rows[i].Seq = int64(3 + i)
		st.Apply(rows[i])
	}
	assert.False(t, st.Busy())

	other := ledger.Fold("c1", sequenced(t, started(t, "r2"), turnStarted(t, "T1", "r2")))
	rows, err = ledger.Exit(other, runner.Exited{RunnerID: "r1", Reason: "exited"}, prompt.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 1, "a late exit closes no turn")
}

func TestExit_FailsTheTurnOfAPromptItsRunnerNeverAnswered(t *testing.T) {
	tests := []struct {
		reason string
		failed []string
	}{
		{"exited", []string{"T1"}},
		{"stopped", nil},
		{"moved", nil},
	}
	for _, tc := range tests {
		t.Run(tc.reason, func(t *testing.T) {
			rows, err := ledger.Exit(carriedPrompts(t), runner.Exited{RunnerID: "run-1", Reason: tc.reason}, prompt.ReasonRunnerExited)
			require.NoError(t, err)

			assert.Equal(t, tc.failed, failedTurns(t, rows))
		})
	}
}

func failedTurns(
	t *testing.T,
	rows []ledgerrow.Row,
) (
	turns []string,
) {
	t.Helper()
	for _, r := range rows {
		if r.Kind != ledgerrow.KindTurnFailed {
			continue
		}
		require.NoError(t, ledger.Check(r))
		turns = append(turns, r.TurnID)
	}
	return turns
}

func TestExit_ClosesTheHeldAsksOfItsRunnerAsProceeded(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		started(t, "r1"), turnStarted(t, "T1", "r1"), ask(t, ledgerask.Ask{AskID: "a1", Answerable: true}),
	))

	rows, err := ledger.Exit(st, runner.Exited{RunnerID: "r1", Reason: "exited"}, prompt.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 3)
	assert.Equal(t,
		[]ledgerrow.Kind{ledgerrow.KindAskResolved, ledgerrow.KindTurnEnded, ledgerrow.KindRunnerExited},
		[]ledgerrow.Kind{rows[0].Kind, rows[1].Kind, rows[2].Kind})
	body, err := ledgerrow.DecodeBody[ledgerask.Resolved](rows[0])
	require.NoError(t, err)
	assert.Equal(t, ledgerask.Resolved{AskID: "a1", Resolution: ledgerask.ResolutionProceeded}, body)

	other := ledger.Fold("c1", sequenced(t,
		started(t, "r2"), turnStarted(t, "T1", "r2"), ask(t, ledgerask.Ask{AskID: "a1", Answerable: true}),
	))
	rows, err = ledger.Exit(other, runner.Exited{RunnerID: "r1", Reason: "exited"}, prompt.ReasonRunnerExited)
	require.NoError(t, err)
	require.Len(t, rows, 1, "a late exit closes no ask of another runner")
}

func TestExit_EndsTheRunnerAndSettlesOnlyWhatItCarried(t *testing.T) {
	rows, err := ledger.Exit(carriedPrompts(t), runner.Exited{RunnerID: "run-1", Reason: "stopped"}, prompt.ReasonDaemonRestart)

	require.NoError(t, err)
	require.NotEmpty(t, rows)
	assert.Equal(t, ledgerrow.KindRunnerExited, rows[0].Kind)
	assert.Equal(t, []prompt.Settled{{RequestID: "r1", Reason: prompt.ReasonDaemonRestart}}, settled(t, rows[1:]),
		"only the pending prompt run-1 carried; r3 was delivered")
}

func TestFold_StopInterruptsEveryLiveSubagent(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		spawned(t, "", ledgersubagent.Start, "tool-1"),
		spawned(t, "", ledgersubagent.Start, "tool-2"),
		spawned(t, "A", ledgersubagent.Bound, "tool-1"),
	))

	rows, err := ledger.Stop(st, "", "", turn.ReasonStopped)
	require.NoError(t, err)
	for i, r := range rows {
		r.Seq = st.Head() + int64(i) + 1
		st.Apply(r)
	}

	assert.False(t, st.Busy())
	a, _ := st.SubagentOf("A")
	unbound, _ := st.SpawnedBy("tool-2")
	assert.Equal(t, ledgersubagent.Interrupted, a.Status)
	assert.Equal(t, ledgersubagent.Interrupted, unbound.Status)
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
				spawned(t, "", ledgersubagent.Start, "tool-1"),
				spawned(t, "A", ledgersubagent.Bound, "tool-1"),
			)),
			[]string{"tool-1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := ledger.Stopping(tt.st, turn.ReasonStopped)

			require.NoError(t, err)
			assert.Equal(t, tt.want, interruptedSpawns(t, rows))
		})
	}
}

func TestState_AnAskIsPendingUntilResolved(t *testing.T) {
	rows := sequenced(t,
		turnStart(t, "T1"),
		ask(t, ledgerask.Ask{AskID: "a1", ToolID: "tool-1", ToolName: "Bash"}),
		ask(t, ledgerask.Ask{AskID: "a2", PromptID: "p2"}),
	)
	st := ledger.Fold("c1", rows)

	pending := st.PendingAsks()
	require.Len(t, pending, 2)
	assert.Equal(t, []string{"a1", "a2"}, []string{pending[0].AskID, pending[1].AskID}, "oldest first")
	assert.Equal(t, "T1", pending[0].TurnID)
	assert.Equal(t, []string{"a1"}, st.AsksOfTool("", "tool-1"))

	resolved, err := ledger.ResolveAsk(st, "a1", ledgerask.ResolutionAnswered, []string{"allow"})
	require.NoError(t, err)
	require.Len(t, resolved, 1)
	resolved[0].Seq = 4
	st.Apply(resolved[0])
	assert.Len(t, st.PendingAsks(), 1)

	again, err := ledger.ResolveAsk(st, "a1", ledgerask.ResolutionAnswered, nil)
	require.NoError(t, err)
	assert.Empty(t, again, "a closed ask is closed once")
}

func TestState_AnOpenCompactionEndsBeforeARowItCannotOutlive(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t, started(t, "r1"), compaction(t, marker.CompactionStarted, "pt-1")))
	scoped := row(t, ledgerrow.KindTurnStarted, "T2", turn.Started{ProviderTurnID: "pt-2"})
	scoped.Scope = "agent-1"
	cases := map[string]struct {
		next ledgerrow.Row
		ends bool
	}{
		"its runner exits":       {exited(t, "r1", "stopped", 0), true},
		"another runner exits":   {exited(t, "r0", "stopped", 0), false},
		"a runner replaces it":   {started(t, "r2"), true},
		"another turn starts":    {row(t, ledgerrow.KindTurnStarted, "T2", turn.Started{ProviderTurnID: "pt-2"}), true},
		"an unnamed turn starts": {row(t, ledgerrow.KindTurnStarted, "T2", turn.Started{}), true},
		"its own turn starts":    {row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{ProviderTurnID: "pt-1"}), false},
		"a subagent turn starts": {scoped, false},
		"a marker":               {compaction(t, marker.CompactionStarted, ""), false},
	}
	for name, c := range cases {
		before, err := st.CompactionEndedBefore(c.next)
		require.NoError(t, err)
		assert.Equal(t, c.ends, len(before) == 1, name)
	}
}

func TestEndCompaction_EndsOnlyAnOpenOne(t *testing.T) {
	open := ledger.Fold("c1", sequenced(t, compaction(t, marker.CompactionStarted, "")))

	rows, err := ledger.EndCompaction(open)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	body, err := ledgerrow.DecodeBody[marker.Marker](rows[0])
	require.NoError(t, err)
	assert.Equal(t, marker.Marker{Kind: marker.CompactionEnded}, body)

	none, err := ledger.EndCompaction(ledger.State{})
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestEndCompaction_KeepsTheDetailTheCompactionStartedWith(t *testing.T) {
	started := row(t, ledgerrow.KindMarker, "", marker.Marker{Kind: marker.CompactionStarted, Detail: "manual"})
	open := ledger.Fold("c1", sequenced(t, started))

	rows, err := ledger.EndCompaction(open)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	body, err := ledgerrow.DecodeBody[marker.Marker](rows[0])
	require.NoError(t, err)
	assert.Equal(t, marker.Marker{Kind: marker.CompactionEnded, Detail: "manual"}, body)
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

func carriedPrompts(t *testing.T) ledger.State {
	t.Helper()
	msg := func(
		requestID,
		runnerID,
		turnID string,
	) ledgerrow.Row {
		return row(t, ledgerrow.KindUserMessage, turnID, prompt.UserMessage{
			RequestID: requestID, Text: requestID, Origin: prompt.OriginCrowbar, RunnerID: runnerID,
		})
	}
	return ledger.Fold("c1", sequenced(t,
		msg("r1", "run-1", "T1"),
		msg("r2", "run-2", "T2"),
		msg("r3", "run-1", "T3"),
		row(t, ledgerrow.KindTurnStarted, "T3", turn.Started{RequestID: "r3"}),
		msg("r4", "", "T4"),
	))
}

func settled(
	t *testing.T,
	rows []ledgerrow.Row,
) (out []prompt.Settled) {
	t.Helper()
	out = make([]prompt.Settled, 0, len(rows))
	for _, r := range rows {
		body, err := ledgerrow.DecodeBody[prompt.Settled](r)
		require.NoError(t, err)
		out = append(out, body)
	}
	return out
}

func TestSettle_SettlesOnlyThePendingPromptsItSelects(t *testing.T) {
	st := carriedPrompts(t)
	first := func(p prompt.Prompt) bool { return p.RequestID == "r1" || p.RequestID == "r3" }

	rows, err := ledger.SettleConsumed(st, first, prompt.ReasonProviderBuiltin)
	require.NoError(t, err)
	assert.Equal(t, []prompt.Settled{{RequestID: "r1", Consumed: true, Reason: "provider_builtin"}},
		settled(t, rows), "r3 is delivered")
}

func TestSettleCarried_SettlesOnlyWhatThatRunnerCarries(t *testing.T) {
	st := carriedPrompts(t)

	rows, err := ledger.SettleCarried(st, "run-1", prompt.ReasonRunnerExited)
	require.NoError(t, err)
	assert.Equal(t, []prompt.Settled{{RequestID: "r1", Reason: "runner_exited"}}, settled(t, rows))

	none, err := ledger.SettleCarried(st, "run-9", prompt.ReasonRunnerExited)
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestSettleOvertaken_SettlesOnlyTheTypedPromptsThatRunnerCarries(t *testing.T) {
	msg := func(
		requestID,
		runnerID,
		delivery string,
	) ledgerrow.Row {
		return row(t, ledgerrow.KindUserMessage, "T-"+requestID, prompt.UserMessage{
			RequestID: requestID, Text: requestID, Origin: prompt.OriginCrowbar, RunnerID: runnerID, Delivery: delivery,
		})
	}
	st := ledger.Fold("c1", sequenced(t,
		msg("typed", "run-1", prompt.DeliveryType),
		msg("restart", "run-1", prompt.DeliveryRestart),
		msg("elsewhere", "run-2", prompt.DeliveryType),
	))

	rows, err := ledger.SettleOvertaken(st, "run-1", nil)
	require.NoError(t, err)
	assert.Equal(t, []prompt.Settled{{RequestID: "typed", Reason: "not_acknowledged"}}, settled(t, rows),
		"a launch is not handed to the composer the other prompt came through")
}

func TestSettleOrphaned_SettlesPromptsWhoseCarrierIsNotLive(t *testing.T) {
	st := carriedPrompts(t)
	live := func(runnerID string) bool { return runnerID == "run-1" }

	rows, err := ledger.SettleOrphaned(st, live)
	require.NoError(t, err)
	assert.Equal(t, []prompt.Settled{{RequestID: "r2", Reason: "runner_exited"}}, settled(t, rows),
		"run-1 is live, and a prompt with no carrier is never orphaned")
}

func interruptedSpawns(
	t *testing.T,
	rows []ledgerrow.Row,
) (
	got []string,
) {
	t.Helper()
	for _, row := range rows {
		body, err := ledgerrow.DecodeBody[ledgersubagent.Body](row)
		require.NoError(t, err)
		assert.Equal(t, ledgersubagent.Stop, body.Phase)
		assert.Equal(t, string(ledgersubagent.Interrupted), body.Status)
		got = append(got, body.SpawnToolID)
	}
	return got
}

func TestStop_RecordsTheCauseItWasGiven(t *testing.T) {
	tests := []struct {
		name  string
		cause string
	}{
		{name: "a person or a key", cause: turn.ReasonStopped},
		{name: "the time limit", cause: turn.ReasonTimedOut},
		{name: "the extension was switched off", cause: turn.ReasonExtensionOff},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rows := sequenced(t, turnStarted(t, "T1", "run-1"), crowbarPrompt(t, "req-1", "queued", "T2"))
			st := ledger.Fold("c1", rows)

			stopped, err := ledger.Stop(st, "", "", tc.cause)

			require.NoError(t, err)
			after := ledger.Fold("c1", sequenced(t, append(rows, stopped...)...))
			last, ok := after.LastTurn()
			require.True(t, ok)
			assert.Equal(t, tc.cause, last.Reason)
			queued, ok := after.Receipt("req-1")
			require.True(t, ok)
			assert.Equal(t, tc.cause, queued.Reason)
		})
	}
}

func TestFold_RemembersWhatCutTheWorkOff(t *testing.T) {
	helper := func(t *testing.T) ledgerrow.Row {
		t.Helper()
		return subagent(t, "a1", ledgersubagent.Start)
	}
	command := func(t *testing.T) ledgerrow.Row {
		t.Helper()
		return shellRow(t, ledgershell.Body{Phase: ledgershell.Start, ShellID: "sh-1"})
	}
	tests := []struct {
		name string
		work func(*testing.T) ledgerrow.Row
		cut  func(*testing.T, ledger.State) []ledgerrow.Row
		want string
	}{
		{name: "nothing was left when the program ended", cut: exitedBy("daemon_restart")},
		{name: "a restart while only a helper worked", work: helper, cut: exitedBy("daemon_restart"), want: "daemon_restart"},
		{name: "a crash while only a command ran", work: command, cut: exitedBy("exited"), want: "exited"},
		{name: "a person stopped a helper", work: helper, cut: stoppedBy(turn.ReasonStopped), want: turn.ReasonStopped},
		{name: "the time limit ended a helper", work: helper, cut: haltedBy(turn.ReasonTimedOut), want: turn.ReasonTimedOut},
		{name: "the extension went off with a command running", work: command, cut: haltedBy(turn.ReasonExtensionOff), want: turn.ReasonExtensionOff},
		{name: "a halt with nothing going changes nothing", cut: haltedBy(turn.ReasonTimedOut)},
		{name: "a person's stop leaves a command running", work: command, cut: stoppedBy(turn.ReasonStopped)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rows := finishedTurn(t, tc.work)

			cut := tc.cut(t, ledger.Fold("c1", rows))
			after := ledger.Fold("c1", sequenced(t, append(rows, cut...)...))

			assert.Equal(t, tc.want, after.Cut())
			again := append(append(rows, cut...), crowbarPrompt(t, "req-2", "next", "T2"))
			assert.Empty(t, ledger.Fold("c1", sequenced(t, again...)).Cut(), "a new message starts afresh")
		})
	}
}

func finishedTurn(
	t *testing.T,
	work func(*testing.T) ledgerrow.Row,
) []ledgerrow.Row {
	t.Helper()
	rows := []ledgerrow.Row{turnStarted(t, "T1", "run-1")}
	if work != nil {
		rows = append(rows, work(t))
	}
	return sequenced(t, append(rows, turnEnded(t, "T1", turn.Ended{Status: "done", RunnerID: "run-1"}))...)
}

func exitedBy(
	reason string,
) func(*testing.T, ledger.State) []ledgerrow.Row {
	return func(
		t *testing.T,
		st ledger.State,
	) []ledgerrow.Row {
		t.Helper()
		rows, err := ledger.Exit(st, runner.Exited{RunnerID: "run-1", Reason: reason}, "runner_exited")
		require.NoError(t, err)
		return rows
	}
}

func stoppedBy(
	cause string,
) func(*testing.T, ledger.State) []ledgerrow.Row {
	return func(
		t *testing.T,
		st ledger.State,
	) []ledgerrow.Row {
		t.Helper()
		rows, err := ledger.Stop(st, "", "", cause)
		require.NoError(t, err)
		return rows
	}
}

func haltedBy(
	cause string,
) func(*testing.T, ledger.State) []ledgerrow.Row {
	return func(
		t *testing.T,
		st ledger.State,
	) []ledgerrow.Row {
		t.Helper()
		rows, err := ledger.Halt(st, "", cause)
		require.NoError(t, err)
		return rows
	}
}
