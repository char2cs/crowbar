package ledger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestReceipt_CarriesWhatTheUserMessageRecorded(t *testing.T) {
	msg := row(t, ledger.KindUserMessage, "T1", ledger.UserMessage{
		RequestID: "r1", Text: "hello", Origin: ledger.OriginCrowbar,
		Delivery: ledger.DeliverySteer, RunnerID: "run-1", Dispatch: "hello, escaped",
	})
	st := ledger.Fold("c1", sequenced(t, msg))

	got, ok := st.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, ledger.Prompt{
		RequestID: "r1", TurnID: "T1", Text: "hello", Dispatch: "hello, escaped", Delivery: "steer", RunnerID: "run-1",
		Status: ledger.PromptStatusPending, At: msg.At,
	}, got)
}

func TestReceipt_RecordsAConsumedSettle(t *testing.T) {
	st := ledger.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "/compact", "T1"),
		row(t, ledger.KindPromptSettled, "", ledger.PromptSettled{
			RequestID: "r1", Consumed: true, Reason: ledger.ReasonProviderBuiltin,
		}),
	))

	got, ok := st.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, ledger.PromptStatusSettled, got.Status)
	assert.True(t, got.Consumed)
	assert.Equal(t, ledger.ReasonProviderBuiltin, got.Reason)
}

func carriedPrompts(t *testing.T) ledger.State {
	t.Helper()
	msg := func(requestID, runnerID, turnID string) ledger.Row {
		return row(t, ledger.KindUserMessage, turnID, ledger.UserMessage{
			RequestID: requestID, Text: requestID, Origin: ledger.OriginCrowbar, RunnerID: runnerID,
		})
	}
	return ledger.Fold("c1", sequenced(t,
		msg("r1", "run-1", "T1"),
		msg("r2", "run-2", "T2"),
		msg("r3", "run-1", "T3"),
		row(t, ledger.KindTurnStarted, "T3", ledger.TurnStarted{RequestID: "r3"}),
		msg("r4", "", "T4"),
	))
}

func settled(t *testing.T, rows []ledger.Row) []ledger.PromptSettled {
	t.Helper()
	out := make([]ledger.PromptSettled, 0, len(rows))
	for _, r := range rows {
		body, err := ledger.DecodeBody[ledger.PromptSettled](r)
		require.NoError(t, err)
		out = append(out, body)
	}
	return out
}

func TestPrompt_RunsTheCommandItWasSentAs(t *testing.T) {
	cases := map[string]struct {
		prompt ledger.Prompt
		runs   bool
	}{
		"the command":            {ledger.Prompt{Text: "/shrink"}, true},
		"with arguments":         {ledger.Prompt{Text: " /shrink keep the tests"}, true},
		"arguments on new lines": {ledger.Prompt{Text: "/shrink\nkeep the tests"}, true},
		"what was dispatched":    {ledger.Prompt{Text: "shrink", Dispatch: "/shrink"}, true},
		"an escaped dispatch":    {ledger.Prompt{Text: "/shrink", Dispatch: "\\/shrink"}, false},
		"a longer command":       {ledger.Prompt{Text: "/shrinkwrap"}, false},
		"words about it":         {ledger.Prompt{Text: "why did /shrink run?"}, false},
	}
	for name, c := range cases {
		assert.Equal(t, c.runs, c.prompt.Runs("/shrink"), name)
	}
	assert.False(t, ledger.Prompt{Text: "hello"}.Runs(""), "no command declared, nothing runs it")
}

func TestSettle_SettlesOnlyThePendingPromptsItSelects(t *testing.T) {
	st := carriedPrompts(t)
	first := func(p ledger.Prompt) bool { return p.RequestID == "r1" || p.RequestID == "r3" }

	rows, err := ledger.Settle(st, first, true, ledger.ReasonProviderBuiltin)
	require.NoError(t, err)
	assert.Equal(t, []ledger.PromptSettled{{RequestID: "r1", Consumed: true, Reason: "provider_builtin"}},
		settled(t, rows), "r3 is delivered")
}

func TestSettleCarried_SettlesOnlyWhatThatRunnerCarries(t *testing.T) {
	st := carriedPrompts(t)

	rows, err := ledger.SettleCarried(st, "run-1", false, ledger.ReasonRunnerExited)
	require.NoError(t, err)
	assert.Equal(t, []ledger.PromptSettled{{RequestID: "r1", Reason: "runner_exited"}}, settled(t, rows))

	none, err := ledger.SettleCarried(st, "run-9", false, ledger.ReasonRunnerExited)
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestSettleOvertaken_SettlesOnlyTheTypedPromptsThatRunnerCarries(t *testing.T) {
	msg := func(requestID, runnerID, delivery string) ledger.Row {
		return row(t, ledger.KindUserMessage, "T-"+requestID, ledger.UserMessage{
			RequestID: requestID, Text: requestID, Origin: ledger.OriginCrowbar, RunnerID: runnerID, Delivery: delivery,
		})
	}
	st := ledger.Fold("c1", sequenced(t,
		msg("typed", "run-1", ledger.DeliveryType),
		msg("restart", "run-1", ledger.DeliveryRestart),
		msg("steer", "run-1", ledger.DeliverySteer),
		msg("elsewhere", "run-2", ledger.DeliveryType),
	))

	rows, err := ledger.SettleOvertaken(st, "run-1")
	require.NoError(t, err)
	assert.Equal(t, []ledger.PromptSettled{{RequestID: "typed", Reason: "not_acknowledged"}}, settled(t, rows),
		"a launch or a steer is not handed to the composer the other prompt came through")
}

func TestSettleOrphaned_SettlesPromptsWhoseCarrierIsNotLive(t *testing.T) {
	st := carriedPrompts(t)
	live := func(runnerID string) bool { return runnerID == "run-1" }

	rows, err := ledger.SettleOrphaned(st, live)
	require.NoError(t, err)
	assert.Equal(t, []ledger.PromptSettled{{RequestID: "r2", Reason: "runner_exited"}}, settled(t, rows),
		"run-1 is live, and a prompt with no carrier is never orphaned")
}
