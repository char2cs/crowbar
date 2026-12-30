package ledger_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerplan "github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	ledgersession "github.com/char2cs/crowbar/api/internal/domain/ledger/session"
	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func TestFold_TurnLifecycle(t *testing.T) {
	rows := sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RequestID: "r1", RunnerID: "run-1", ProviderTurnID: "p1"}),
	)
	st := ledger.Fold("c1", rows)
	running, ok := st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, turn.Turn{
		ID: "T1", ProviderTurnID: "p1", RunnerID: "run-1", RequestID: "r1",
		Status: turn.StatusRunning, StartedAt: rows[1].At,
	}, running)
	assert.True(t, st.Busy())
	assert.True(t, st.HasOpenWork(), "a running turn is unfinished work")

	ended := turnEnded(t, "T1", turn.Ended{Status: "done"})
	ended.Seq = 3
	st.Apply(ended)
	_, ok = st.RunningTurn()
	assert.False(t, ok)
	assert.False(t, st.Busy())
	assert.False(t, st.HasOpenWork())

	late := turnEnded(t, "T1", turn.Ended{Status: "interrupted", Reason: turn.ReasonStopped})
	late.Seq = 4
	before := st.Clone()
	st.Apply(late)
	assert.Equal(t, before.Busy(), st.Busy(), "a late close changes nothing")
	_, ok = st.RunningTurn()
	assert.False(t, ok)

	for i, r := range sequenced(t,
		turnStarted(t, "T2", "run-1"),
		row(t, ledgerrow.KindTurnFailed, "T2", turn.Failed{Reason: "usage_limit", Detail: "limit reached"}),
	) {
		r.Seq = int64(5 + i)
		st.Apply(r)
	}
	_, ok = st.RunningTurn()
	assert.False(t, ok, "T2 failed")
	assert.False(t, st.Busy())
}

func TestFold_ATurnStartedOverAnOpenTurnIsLate(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		crowbarPrompt(t, "r2", "b", "T2"),
		row(t, ledgerrow.KindTurnStarted, "T2", turn.Started{RequestID: "r2", RunnerID: "run-1"}),
	))
	running, ok := st.RunningTurn()
	require.True(t, ok)
	assert.Equal(t, "T1", running.ID)
	assert.Len(t, st.PendingPrompts(), 1, "a refused start delivers nothing")

	st = ledger.Fold("c1", sequenced(t,
		turnStarted(t, "T1", "run-1"),
		turnEnded(t, "T1", turn.Ended{Status: "done"}),
		turnStarted(t, "T1", "run-1"),
	))
	_, ok = st.RunningTurn()
	assert.False(t, ok, "a closed turn never reopens")
}

func TestFold_AConversationHasTurnedOnceATurnStartsOnIt(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", ledgersession.CauseAssigned, ""),
		bound(t, "p2", "X1", ledgersession.CauseAnnounced, ""),
		turnedOn(t, "p1", "S1"),
		row(t, ledgerrow.KindTurnStarted, "T-none", turn.Started{}),
		bound(t, "p1", "S2", ledgersession.CauseAnnounced, "S1"),
		bound(t, "p1", "S1", ledgersession.CauseAnnounced, "S2"),
	))

	p1, _ := st.Conversation("p1")
	assert.True(t, p1.Turned, "a session keeps having turned when the chat returns to it")
	p2, _ := st.Conversation("p2")
	assert.False(t, p2.Turned, "a turn names its own conversation only")
	assert.False(t, st.Conversations()[2].Turned, "S2 was bound but never turned")
}

func TestFold_ASessionPersistedAtTurnEndTurnsOnlyWhenItsTurnIsDone(t *testing.T) {
	onEnd := func(turnID string) ledgerrow.Row {
		return row(t, ledgerrow.KindTurnStarted, turnID, turn.Started{
			RunnerID: "run-1", Provider: "p1", SessionID: "S1", Persists: turn.PersistsEnd,
		})
	}
	st := ledger.Fold("c1", sequenced(t, bound(t, "p1", "S1", ledgersession.CauseAssigned, ""), onEnd("T1")))
	c, _ := st.Conversation("p1")
	assert.False(t, c.Turned, "the turn has not completed")

	failed := ledger.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", ledgersession.CauseAssigned, ""), onEnd("T1"),
		turnEnded(t, "T1", turn.Ended{Status: "interrupted", Reason: turn.ReasonStopped}),
		onEnd("T2"),
		row(t, ledgerrow.KindTurnFailed, "T2", turn.Failed{Reason: "overloaded"}),
	))
	c, _ = failed.Conversation("p1")
	assert.False(t, c.Turned, "an interrupted or failed turn never completed")

	done := ledger.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", ledgersession.CauseAssigned, ""), onEnd("T1"),
		turnEnded(t, "T1", turn.Ended{Status: "done"}),
	))
	c, _ = done.Conversation("p1")
	assert.True(t, c.Turned)

	onStart := ledger.Fold("c1", sequenced(t,
		bound(t, "p1", "S1", ledgersession.CauseAssigned, ""),
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{
			RunnerID: "run-1", Provider: "p1", SessionID: "S1", Persists: turn.PersistsStart,
		}),
	))
	c, _ = onStart.Conversation("p1")
	assert.True(t, c.Turned)
}

func TestState_KeysOutlastOnlyTheTwoNewestTurns(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), toolCall(t, "", "tool-1", tool.Pre, "Bash"), finalText(t, 0, "x"),
		ended(t, "T1"), turnStart(t, "T2"), ended(t, "T2"),
	))
	assert.True(t, st.HasToolPhase("", "tool-1", tool.Pre), "the turn before the newest is kept")
	found, ok := st.ProviderTurn("p-T1")
	require.True(t, ok)
	assert.Equal(t, "T1", found)

	st.Apply(ledgerrow.Row{Seq: 7, Kind: ledgerrow.KindTurnStarted, TurnID: "T3", Body: turnStart(t, "T3").Body})
	assert.False(t, st.HasToolPhase("", "tool-1", tool.Pre))
	assert.False(t, st.HasChunk("", "m", 0))
	_, ok = st.ProviderTurn("p-T1")
	assert.False(t, ok)
	_, ok = st.ProviderTurn("")
	assert.False(t, ok, "no id names no turn")
}

func TestState_AsksDoNotOutliveTheirTurnOrTheirRunner(t *testing.T) {
	ends := map[string]ledgerrow.Row{
		"its turn ended":  ended(t, "T1"),
		"its turn failed": row(t, ledgerrow.KindTurnFailed, "T1", turn.Failed{Reason: "rate_limit"}),
		"its runner exited": row(t, ledgerrow.KindRunnerExited, "",
			runner.Exited{RunnerID: "run-1", Reason: "exited"}),
	}
	for name, end := range ends {
		t.Run(name, func(t *testing.T) {
			st := ledger.Fold("c1", sequenced(t,
				turnStart(t, "T1"), ask(t, ledgerask.Ask{AskID: "a1", Answerable: true}), end,
			))
			assert.Empty(t, st.PendingAsks())
		})
	}
}

func TestState_AHeldAskOutlivesAnEndASubagentRunsPast(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), subagent(t, "A", ledgersubagent.Start),
		ask(t, ledgerask.Ask{AskID: "held", Answerable: true}),
		ask(t, ledgerask.Ask{AskID: "unheld"}),
		scoped(t, ledgerrow.KindAsk, "T1", "A", ledgerask.Ask{AskID: "held-in-A", Event: "permission", Answerable: true}),
		row(t, ledgerrow.KindTurnEnded, "T1", turn.Ended{Status: "done", RunnerID: "run-1"}),
	))
	open := func() (ids []string) {
		for _, a := range st.PendingAsks() {
			ids = append(ids, a.AskID)
		}
		return ids
	}
	assert.Equal(t, []string{"held", "held-in-A"}, open(), "nothing holds the unheld one")

	stop := subagent(t, "A", ledgersubagent.Stop)
	stop.Seq = 7
	st.Apply(stop)
	assert.Equal(t, []string{"held"}, open(), "A's ask closes with A")
}

func TestFold_ARunnersExitClosesOnlyWhatItRan(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		started(t, "r1"), turnStarted(t, "T1", "r1"),
		scoped(t, ledgerrow.KindSubagent, "T1", "S1", ledgersubagent.Body{Phase: ledgersubagent.Start}),
		turnEnded(t, "T1", turn.Ended{Status: "done", RunnerID: "r1"}),
		started(t, "r2"), turnStarted(t, "T2", "r2"),
		scoped(t, ledgerrow.KindSubagent, "T2", "S2", ledgersubagent.Body{Phase: ledgersubagent.Start}),
		row(t, ledgerrow.KindAsk, "T2", ledgerask.Ask{AskID: "A2", Event: "permission"}),
		exited(t, "r1", "exited", 0),
	))

	assert.Len(t, st.PendingAsks(), 1, "r2's ask outlives r1's exit")
	assert.True(t, st.ScopeWaits("S2"))
	assert.True(t, st.ScopeOpen("S1"), "its late reports still reach it")
	s1, _ := st.SubagentOf("S1")
	assert.Equal(t, ledgersubagent.Interrupted, s1.Status, "its runner is gone")

	end := exited(t, "r2", "exited", 0)
	end.Seq = st.Head() + 1
	st.Apply(end)
	assert.Empty(t, st.PendingAsks())
	assert.False(t, st.ScopeWaits("S2"))
}

func TestFold_ARunnersExitStopsItsLiveShellsAndNoOthers(t *testing.T) {
	start := func(
		found,
		id string,
	) ledgerrow.Row {
		return row(t, ledgerrow.KindShell, found, ledgershell.Body{Phase: ledgershell.Start, ShellID: id})
	}
	st := ledger.Fold("c1", sequenced(t, turnStart(t, "T1"), start("T1", "a"), ended(t, "T1"),
		row(t, ledgerrow.KindTurnStarted, "T2", turn.Started{RunnerID: "run-2"}), start("T2", "kept"),
		exited(t, "run-1", "crashed", 1)))

	a, _ := st.ShellOf("a")
	assert.Equal(t, ledgershell.Stopped, a.Status, "its process died with the runner")
	kept, _ := st.ShellOf("kept")
	assert.True(t, kept.Live(), "another runner's shell stays")
}

func TestFold_AShellRunsUntilItsFirstEndAndKeepsNoChatBusy(t *testing.T) {
	start := ledgershell.Body{Phase: ledgershell.Start, ShellID: "s", Command: "make dev", Label: "dev"}
	st := ledger.Fold("c1", sequenced(t, turnStart(t, "T1"), shellRow(t, start), ended(t, "T1")))

	shell, ok := st.ShellOf("s")
	require.True(t, ok)
	assert.True(t, shell.Live())
	assert.False(t, st.Busy(), "a shell is not the chat's work")

	st = ledger.Fold("c1", sequenced(t, turnStart(t, "T1"), shellRow(t, start), ended(t, "T1"),
		shellRow(t, ledgershell.Body{Phase: ledgershell.End, ShellID: "s", Status: ledgershell.Failed}),
		shellRow(t, ledgershell.Body{Phase: ledgershell.End, ShellID: "s", Status: ledgershell.Stopped})))
	shell, _ = st.ShellOf("s")
	assert.False(t, shell.Live())
	assert.Equal(t, ledgershell.Failed, shell.Status, "its first end is its end")
}

func TestFold_ASubagentOutlivesItsParentTurnAndKeepsTheChatBusy(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"),
		spawned(t, "", ledgersubagent.Start, "tool-1"),
		spawned(t, "A", ledgersubagent.Bound, "tool-1"),
		ended(t, "T1"),
	))

	require.True(t, st.Busy(), "a running subagent keeps the chat busy past its turn")
	a, ok := st.SubagentOf("A")
	require.True(t, ok)
	assert.Equal(t, "tool-1", a.SpawnToolID)
	assert.Equal(t, "T1", a.TurnID)
	assert.False(t, st.ScopeWaits("A"), "what it asks after the end is no longer waited on")

	stop := scoped(t, ledgerrow.KindSubagent, "T1", "A", ledgersubagent.Body{
		Phase: ledgersubagent.Stop, Result: "found it", Usage: &ledgersubagent.Usage{Tokens: 9, ToolUses: 2},
	})
	stop.Seq = 5
	st.Apply(stop)
	assert.False(t, st.Busy())
	a, _ = st.SubagentOf("A")
	assert.Equal(t, ledgersubagent.Done, a.Status)
	assert.Equal(t, "found it", a.Result)
	assert.Equal(t, ledgersubagent.Usage{Tokens: 9, ToolUses: 2}, a.Usage)
}

func TestFold_AnUnboundSubagentIsAbandonedWhenItsTurnEnds(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), spawned(t, "", ledgersubagent.Start, "tool-1"),
	))
	require.True(t, st.Busy())
	starting, ok := st.SpawnedBy("tool-1")
	require.True(t, ok)
	assert.Equal(t, ledgersubagent.Starting, starting.Status)

	st.Apply(ledgerrow.Row{Seq: 3, Kind: ledgerrow.KindTurnEnded, TurnID: "T1", Body: ended(t, "T1").Body})

	assert.False(t, st.Busy(), "nothing bound it, so nothing keeps the chat busy")
	gone, _ := st.SpawnedBy("tool-1")
	assert.Equal(t, ledgersubagent.Abandoned, gone.Status)
}

func TestFold_ARunnersExitInterruptsItsSubagents(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		turnStart(t, "T1"), subagent(t, "A", ledgersubagent.Start), ended(t, "T1"),
		row(t, ledgerrow.KindRunnerExited, "", runner.Exited{RunnerID: "run-1", Reason: "exited"}),
	))

	assert.False(t, st.Busy())
	assert.False(t, st.ScopeWaits("A"))
	assert.True(t, st.ScopeOpen("A"), "its late reports still reach it")
}

func TestFold_AMarkerIsShownNotFolded(t *testing.T) {
	changed, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", marker.Marker{Kind: marker.SessionChanged, Detail: "S2"})
	require.NoError(t, err)

	st := ledger.Fold("c1", sequenced(t, changed))

	assert.Empty(t, st.Conversations())
	assert.Equal(t, int64(1), st.Head())
}

func TestMove_DoneLeavesTheOldFolderAndOwesTheNextPromptANote(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		moveRow(t, move.Move{Phase: move.Requested, RequestID: "m1", To: "ws-b"}),
		moveRow(t, move.Move{
			Phase: move.Done, RequestID: "m1", From: "ws-a", To: "ws-b",
			FromDir: "/home/p", ToDir: "/wt/b2", Note: "You are on branch b2.",
		}),
	))
	_, pending := st.PendingMove()
	assert.False(t, pending)
	assert.Equal(t, []string{"/home/p"}, st.LeftDirs())
	note := st.MoveNote()
	assert.Contains(t, note, "/wt/b2")
	assert.Contains(t, note, "You are on branch b2.")
	assert.Contains(t, note, "/home/p")
	assert.Contains(t, note, "not brought over")

	st.Apply(withSeq(crowbarPrompt(t, "r1", "a", "T1"), 3))
	st.Apply(withSeq(row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RequestID: "r1", RunnerID: "run-1"}), 4))
	assert.Empty(t, st.MoveNote(), "the note rides one delivered prompt")
	assert.Equal(t, []string{"/home/p"}, st.LeftDirs(), "the folder stays guarded")
}

func checkRow[B any](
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

func TestCheck_RoutesEveryKindToItsOwnRules(t *testing.T) {
	cases := []struct {
		name string
		good ledgerrow.Row
		bad  ledgerrow.Row
	}{
		{
			"user_message",
			checkRow(t, ledgerrow.KindUserMessage, "T1", "", ledgerprompt.UserMessage{RequestID: "r1", Text: "a", Origin: ledgerprompt.OriginCrowbar}),
			checkRow(t, ledgerrow.KindUserMessage, "", "", ledgerprompt.UserMessage{RequestID: "r1", Text: "a", Origin: ledgerprompt.OriginCrowbar}),
		},
		{
			"prompt_settled",
			checkRow(t, ledgerrow.KindPromptSettled, "", "", ledgerprompt.Settled{RequestID: "r1"}),
			checkRow(t, ledgerrow.KindPromptSettled, "", "", "settled"),
		},
		{
			"turn_started",
			checkRow(t, ledgerrow.KindTurnStarted, "T1", "", turn.Started{RequestID: "r1"}),
			checkRow(t, ledgerrow.KindTurnStarted, "", "", turn.Started{RequestID: "r1"}),
		},
		{
			"turn_ended",
			checkRow(t, ledgerrow.KindTurnEnded, "T1", "", turn.Ended{Status: string(turn.StatusDone)}),
			checkRow(t, ledgerrow.KindTurnEnded, "T1", "", turn.Ended{Status: "running"}),
		},
		{
			"turn_failed",
			checkRow(t, ledgerrow.KindTurnFailed, "T1", "", turn.Failed{Reason: "x"}),
			checkRow(t, ledgerrow.KindTurnFailed, "T1", "", turn.Failed{}),
		},
		{
			"session_bound",
			checkRow(t, ledgerrow.KindSessionBound, "", "", ledgersession.Bound{Provider: "claude", SessionID: "s", Cause: ledgersession.CauseFresh}),
			checkRow(t, ledgerrow.KindSessionBound, "", "", ledgersession.Bound{Provider: "claude", SessionID: "s", Cause: "other"}),
		},
		{
			"session_lost",
			checkRow(t, ledgerrow.KindSessionLost, "", "", ledgersession.Lost{Provider: "claude", SessionID: "s"}),
			checkRow(t, ledgerrow.KindSessionLost, "", "", ledgersession.Lost{Provider: "claude"}),
		},
		{
			"runner_started",
			checkRow(t, ledgerrow.KindRunnerStarted, "", "", runner.Started{RunnerID: "r1", Provider: "claude"}),
			checkRow(t, ledgerrow.KindRunnerStarted, "", "", runner.Started{Provider: "claude"}),
		},
		{
			"runner_exited",
			checkRow(t, ledgerrow.KindRunnerExited, "", "", runner.Exited{RunnerID: "r1", Reason: "exited"}),
			checkRow(t, ledgerrow.KindRunnerExited, "", "", runner.Exited{RunnerID: "r1"}),
		},
		{
			"marker",
			checkRow(t, ledgerrow.KindMarker, "", "", marker.Marker{Kind: marker.Warning}),
			checkRow(t, ledgerrow.KindMarker, "", "", marker.Marker{Kind: "other"}),
		},
		{
			"assistant_text",
			checkRow(t, ledgerrow.KindAssistantText, "T1", "", ledgermessage.AssistantText{MessageID: "m", Index: ledgermessage.IndexComplete, Text: "a"}),
			checkRow(t, ledgerrow.KindAssistantText, "T1", "", ledgermessage.AssistantText{Index: ledgermessage.IndexComplete}),
		},
		{
			"reasoning",
			checkRow(t, ledgerrow.KindReasoning, "T1", "", ledgermessage.Reasoning{Text: "a"}),
			checkRow(t, ledgerrow.KindReasoning, "T1", "", ledgermessage.Reasoning{}),
		},
		{
			"tool_call",
			checkRow(t, ledgerrow.KindToolCall, "", "", tool.Call{ToolID: "t", Phase: tool.Pre}),
			checkRow(t, ledgerrow.KindToolCall, "", "", tool.Call{Phase: tool.Pre}),
		},
		{
			"ask",
			checkRow(t, ledgerrow.KindAsk, "", "", ledgerask.Ask{AskID: "a", Event: "raised"}),
			checkRow(t, ledgerrow.KindAsk, "", "", ledgerask.Ask{Event: "raised"}),
		},
		{
			"ask_resolved",
			checkRow(t, ledgerrow.KindAskResolved, "", "", ledgerask.Resolved{AskID: "a", Resolution: ledgerask.ResolutionAnswered}),
			checkRow(t, ledgerrow.KindAskResolved, "", "", ledgerask.Resolved{AskID: "a", Resolution: "other"}),
		},
		{
			"subagent",
			checkRow(t, ledgerrow.KindSubagent, "", "A", ledgersubagent.Body{Phase: ledgersubagent.Start}),
			checkRow(t, ledgerrow.KindSubagent, "", "", ledgersubagent.Body{Phase: ledgersubagent.Start}),
		},
		{
			"plan",
			checkRow(t, ledgerrow.KindPlan, "T1", "", ledgerplan.Plan{Op: ledgerplan.Replace, Items: []ledgerplan.Item{{Text: "x"}}}),
			checkRow(t, ledgerrow.KindPlan, "T1", "", ledgerplan.Plan{}),
		},
		{
			"move",
			checkRow(t, ledgerrow.KindMove, "", "", move.Move{Phase: move.Done, RequestID: "r1"}),
			checkRow(t, ledgerrow.KindMove, "", "", move.Move{Phase: move.Requested}),
		},
		{
			"shell",
			checkRow(t, ledgerrow.KindShell, "T1", "", ledgershell.Body{Phase: ledgershell.Stopping, ShellID: "s"}),
			checkRow(t, ledgerrow.KindShell, "T1", "", ledgershell.Body{Phase: ledgershell.Stopping}),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, ledger.Check(tc.good))
			assert.ErrorIs(t, ledger.Check(tc.bad), ledgerrow.ErrMalformed)
		})
	}
}

func TestCheck_RefusesUnknownKindsAndUndecodableBodies(t *testing.T) {
	message := checkRow(t, ledgerrow.KindUserMessage, "T1", "",
		ledgerprompt.UserMessage{RequestID: "r1", Text: "a", Origin: ledgerprompt.OriginCrowbar})
	unknown := message
	unknown.Kind = "assistant_shout"
	undecodable := message
	undecodable.Body = json.RawMessage("{")
	for name, r := range map[string]ledgerrow.Row{"an unknown kind": unknown, "an undecodable body": undecodable} {
		t.Run(name, func(t *testing.T) {
			assert.ErrorIs(t, ledger.Check(r), ledgerrow.ErrMalformed)
		})
	}
}

func TestCheck_TurnEndRowsNameTheirTurn(t *testing.T) {
	for name, r := range map[string]ledgerrow.Row{
		"ended without a turn":    turnEnded(t, "", turn.Ended{Status: "done"}),
		"ended without a status":  turnEnded(t, "T1", turn.Ended{}),
		"ended as failed":         turnEnded(t, "T1", turn.Ended{Status: "failed"}),
		"failed without a turn":   row(t, ledgerrow.KindTurnFailed, "", turn.Failed{Reason: "overloaded"}),
		"failed without a reason": row(t, ledgerrow.KindTurnFailed, "T1", turn.Failed{}),
	} {
		require.ErrorIs(t, ledger.Check(r), ledgerrow.ErrMalformed, name)
	}
	require.NoError(t, ledger.Check(turnEnded(t, "T1", turn.Ended{Status: "interrupted"})))
	require.NoError(t, ledger.Check(row(t, ledgerrow.KindTurnFailed, "T1", turn.Failed{Reason: "x"})))
	assert.NotPanics(t, func() {
		var st ledger.State
		st.Apply(ledgerrow.Row{Seq: 1, Kind: ledgerrow.KindTurnEnded, Body: []byte("{")})
		st.Apply(ledgerrow.Row{Seq: 2, Kind: ledgerrow.KindTurnFailed, Body: []byte("{")})
	})
}

func TestFold_ATurnIsOwedUntilSomethingPaysIt(t *testing.T) {
	owed := func(t *testing.T) ledgerrow.Row {
		t.Helper()
		return row(t, ledgerrow.KindTurnOwed, "", turn.Owed{Owed: true})
	}
	paid := func(t *testing.T) ledgerrow.Row {
		t.Helper()
		return row(t, ledgerrow.KindTurnOwed, "", turn.Owed{})
	}
	tests := []struct {
		name string
		then []func(*testing.T) ledgerrow.Row
		owed bool
		cut  string
	}{
		{name: "owed", owed: true},
		{name: "the next turn pays", then: []func(*testing.T) ledgerrow.Row{turnBegun}},
		{name: "the provider saying it is idle pays", then: []func(*testing.T) ledgerrow.Row{paid}},
		{name: "the program ending pays, and cut the work off", then: []func(*testing.T) ledgerrow.Row{programGone}, cut: "daemon_restart"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := foldedAfter(t, owed, tc.then)

			assert.Equal(t, tc.owed, got.TurnOwed())
			assert.Equal(t, tc.cut, got.Cut())
		})
	}
}

func turnBegun(t *testing.T) ledgerrow.Row {
	t.Helper()
	return turnStarted(t, "T9", "run-1")
}

func programGone(t *testing.T) ledgerrow.Row {
	t.Helper()
	return exited(t, "run-1", "daemon_restart", 0)
}

func foldedAfter(
	t *testing.T,
	first func(*testing.T) ledgerrow.Row,
	then []func(*testing.T) ledgerrow.Row,
) ledger.State {
	t.Helper()
	rows := []ledgerrow.Row{started(t, "run-1"), first(t)}
	for _, next := range then {
		rows = append(rows, next(t))
	}
	return ledger.Fold("c1", sequenced(t, rows...))
}
