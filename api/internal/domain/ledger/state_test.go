package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	ledgersession "github.com/char2cs/crowbar/api/internal/domain/ledger/session"
	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func sequenced(
	t *testing.T,
	rows ...ledgerrow.Row,
) []ledgerrow.Row {
	t.Helper()
	for i := range rows {
		rows[i].ChatID = "c1"
		rows[i].Seq = int64(i + 1)
	}
	return rows
}

func row[B any](
	t *testing.T,
	kind ledgerrow.Kind,
	turnID string,
	body B,
) ledgerrow.Row {
	t.Helper()
	r, err := ledgerrow.NewRow(kind, turnID, "", body)
	require.NoError(t, err)
	return r
}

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

func crowbarPrompt(
	t *testing.T,
	requestID,
	text,
	turnID string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindUserMessage, turnID, prompt.UserMessage{
		RequestID: requestID, Text: text, Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryRestart,
	})
}

func turnStart(
	t *testing.T,
	turnID string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindTurnStarted, turnID, turn.Started{RunnerID: "run-1", ProviderTurnID: "p-" + turnID})
}

func ended(
	t *testing.T,
	turnID string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindTurnEnded, turnID, turn.Ended{Status: "done", RunnerID: "run-1"})
}

func started(
	t *testing.T,
	runnerID string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindRunnerStarted, "", runner.Started{RunnerID: runnerID, Provider: "claude"})
}

func exited(
	t *testing.T,
	runnerID,
	reason string,
	code int,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindRunnerExited, "", runner.Exited{RunnerID: runnerID, Reason: reason, ExitCode: code})
}

func turnStarted(
	t *testing.T,
	turnID,
	runnerID string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindTurnStarted, turnID, turn.Started{RunnerID: runnerID})
}

func turnEnded(
	t *testing.T,
	turnID string,
	body turn.Ended,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindTurnEnded, turnID, body)
}

func bound(
	t *testing.T,
	provider,
	session,
	cause,
	previous string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindSessionBound, "", ledgersession.Bound{
		Provider: provider, SessionID: session, Cause: cause, Previous: previous,
	})
}

func turnedOn(
	t *testing.T,
	provider,
	session string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindTurnStarted, "T-"+session, turn.Started{Provider: provider, SessionID: session})
}

func lostS1(
	t *testing.T,
	provider string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindSessionLost, "", ledgersession.Lost{Provider: provider, SessionID: "S1", Reason: "refused"})
}

func ask(
	t *testing.T,
	a ledgerask.Ask,
) ledgerrow.Row {
	t.Helper()
	if a.Event == "" {
		a.Event = "permission"
	}
	return row(t, ledgerrow.KindAsk, "T1", a)
}

func subagent(
	t *testing.T,
	scope,
	phase string,
) ledgerrow.Row {
	t.Helper()
	return scoped(t, ledgerrow.KindSubagent, "T1", scope, ledgersubagent.Body{Phase: phase, Type: "explorer"})
}

func spawned(
	t *testing.T,
	scope,
	phase,
	toolID string,
) ledgerrow.Row {
	t.Helper()
	return scoped(t, ledgerrow.KindSubagent, "T1", scope, ledgersubagent.Body{Phase: phase, SpawnToolID: toolID})
}

func withSeq(
	r ledgerrow.Row,
	seq int64,
) ledgerrow.Row {
	r.ChatID, r.Seq = "c1", seq
	return r
}

func text(
	t *testing.T,
	turnID,
	messageID string,
	index int,
	s string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindAssistantText, turnID, ledgermessage.AssistantText{
		MessageID: messageID, Index: index, Text: s,
	})
}

func complete(
	t *testing.T,
	turnID,
	messageID,
	s string,
) ledgerrow.Row {
	t.Helper()
	return text(t, turnID, messageID, ledgermessage.IndexComplete, s)
}

func lateText(
	t *testing.T,
	messageID,
	reply string,
	index int,
	s string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindAssistantText, "T1", ledgermessage.AssistantText{
		MessageID: messageID, Index: index, Text: s, Reply: reply,
	})
}

func moveRow(
	t *testing.T,
	m move.Move,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindMove, "", m)
}

func compaction(
	t *testing.T,
	providerTurnID string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindMarker, "", marker.Marker{Kind: marker.CompactionStarted, ProviderTurnID: providerTurnID})
}

func TestFold_PromptLifecycle(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RequestID: "r1", RunnerID: "run-1"}),
		row(t, ledgerrow.KindTurnEnded, "T1", turn.Ended{Status: "done"}),
		crowbarPrompt(t, "r2", "b", "T2"),
		row(t, ledgerrow.KindPromptSettled, "", prompt.Settled{RequestID: "r2", Reason: prompt.ReasonRunnerExited}),
	))

	first, ok := st.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, prompt.StatusDelivered, first.Status)
	assert.Equal(t, "T1", first.TurnID)
	assert.Equal(t, "a", first.Text)

	second, ok := st.Receipt("r2")
	require.True(t, ok)
	assert.Equal(t, prompt.StatusSettled, second.Status)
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
	st := ledger.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, ledgerrow.KindUserMessage, "T2", prompt.UserMessage{Text: "typed", Origin: prompt.OriginProvider}),
		row(t, ledgerrow.KindTurnStarted, "T2", turn.Started{RunnerID: "run-1"}),
		row(t, ledgerrow.KindUserMessage, "T3", prompt.UserMessage{Text: "<agent-message>", Origin: prompt.OriginHarness}),
		row(t, ledgerrow.KindTurnStarted, "T3", turn.Started{RunnerID: "run-1"}),
	))

	pending := st.PendingPrompts()
	require.Len(t, pending, 1)
	assert.Equal(t, "r1", pending[0].RequestID)
	assert.Equal(t, prompt.StatusPending, pending[0].Status)
	assert.True(t, st.HasOpenWork())
	_, ok := st.Receipt("")
	assert.False(t, ok, "a provider or harness message is no crowbar prompt")
}

func TestFold_PendingPromptsAreOldestFirst(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		crowbarPrompt(t, "r2", "b", "T2"),
		crowbarPrompt(t, "r3", "c", "T3"),
		row(t, ledgerrow.KindTurnStarted, "T2", turn.Started{RequestID: "r2"}),
	))

	pending := st.PendingPrompts()
	require.Len(t, pending, 2)
	assert.Equal(t, []string{"r1", "r3"}, []string{pending[0].RequestID, pending[1].RequestID})
}

func TestFold_LateRowsChangeNothing(t *testing.T) {
	rows := sequenced(t,
		crowbarPrompt(t, "r1", "a", "T1"),
		row(t, ledgerrow.KindTurnStarted, "T1", turn.Started{RequestID: "r1"}),
		row(t, ledgerrow.KindTurnStarted, "T9", turn.Started{RequestID: "unknown"}),
		row(t, ledgerrow.KindPromptSettled, "", prompt.Settled{RequestID: "r1", Reason: prompt.ReasonRunnerExited}),
		row(t, ledgerrow.KindPromptSettled, "", prompt.Settled{RequestID: "unknown"}),
		crowbarPrompt(t, "r1", "a different text", "T5"),
	)
	st := ledger.Fold("c1", rows)

	got, ok := st.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, prompt.StatusDelivered, got.Status)
	assert.Equal(t, "a", got.Text)
	assert.Equal(t, "T1", got.TurnID)
	assert.Empty(t, got.Reason)
	_, ok = st.Receipt("unknown")
	assert.False(t, ok)

	assert.NotPanics(t, func() {
		st.Apply(ledgerrow.Row{Seq: 7, Kind: "assistant_shout"})
		st.Apply(ledgerrow.Row{Seq: 8, Kind: ledgerrow.KindUserMessage, Body: []byte("{")})
		st.Apply(ledgerrow.Row{Seq: 9, Kind: ledgerrow.KindTurnStarted, Body: []byte("{")})
		st.Apply(ledgerrow.Row{Seq: 10, Kind: ledgerrow.KindPromptSettled, Body: []byte("{")})
	})
	assert.Equal(t, int64(10), st.Head())
	assert.Empty(t, st.PendingPrompts())
}

func TestState_CloneIsIndependentOfTheOriginal(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t, crowbarPrompt(t, "r1", "a", "T1")))
	snapshot := st.Clone()

	st.Apply(ledgerrow.Row{
		Seq: 2, Kind: ledgerrow.KindTurnStarted, TurnID: "T1", Body: []byte(`{"requestId":"r1"}`),
	})

	got, ok := snapshot.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, prompt.StatusPending, got.Status, "a clone must not see rows applied to its original")
	assert.Len(t, snapshot.PendingPrompts(), 1)
	assert.Equal(t, int64(1), snapshot.Head())
}

func TestFold_LiveRunnerAndLastExit(t *testing.T) {
	rows := sequenced(t, started(t, "r1"), exited(t, "r1", "stopped", 0), started(t, "r2"))
	st := ledger.Fold("c1", rows)

	live, ok := st.LiveRunner()
	require.True(t, ok)
	assert.Equal(t, "r2", live.RunnerID)
	assert.Equal(t, "claude", live.Provider)
	last, ok := st.LastExit()
	require.True(t, ok)
	assert.Equal(t, runner.Exit{RunnerID: "r1", Reason: "stopped", At: rows[1].At}, last)
	assert.True(t, st.HasOpenWork(), "a live runner is unfinished work")

	end := exited(t, "r2", "exited", 143)
	end.Seq = 4
	st.Apply(end)
	_, ok = st.LiveRunner()
	assert.False(t, ok)
	last, ok = st.LastExit()
	require.True(t, ok)
	assert.Equal(t, "exited", last.Reason)
	assert.Equal(t, 143, last.ExitCode)
	assert.False(t, st.HasOpenWork())
}

func toolCall(
	t *testing.T,
	scope,
	toolID,
	phase,
	name string,
) ledgerrow.Row {
	t.Helper()
	return scoped(t, ledgerrow.KindToolCall, "T1", scope, tool.Call{ToolID: toolID, Phase: phase, Name: name})
}

func finalText(
	t *testing.T,
	index int,
	s string,
) ledgerrow.Row {
	t.Helper()
	return row(t, ledgerrow.KindAssistantText, "T1", ledgermessage.AssistantText{
		MessageID: "m", Index: index, Final: true, Text: s,
	})
}

func shellRow(
	t *testing.T,
	body ledgershell.Body,
) ledgerrow.Row {
	t.Helper()
	return scoped(t, ledgerrow.KindShell, "T1", "", body)
}
