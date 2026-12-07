package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestReceipt_CarriesWhatTheUserMessageRecorded(t *testing.T) {
	msg := row(t, transcript.KindUserMessage, "T1", transcript.UserMessage{
		RequestID: "r1", Text: "hello", Origin: transcript.OriginCrowbar,
		Delivery: transcript.DeliveryType, RunnerID: "run-1", Dispatch: "hello, escaped",
	})
	st := transcript.Fold("c1", sequenced(t, msg))

	got, ok := st.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, transcript.Prompt{
		RequestID: "r1", TurnID: "T1", Text: "hello", Dispatch: "hello, escaped", Delivery: "type", RunnerID: "run-1",
		Status: transcript.PromptStatusPending, At: msg.At,
	}, got)
}

func TestReceipt_RecordsAConsumedSettle(t *testing.T) {
	st := transcript.Fold("c1", sequenced(t,
		crowbarPrompt(t, "r1", "/compact", "T1"),
		row(t, transcript.KindPromptSettled, "", transcript.PromptSettled{
			RequestID: "r1", Consumed: true, Reason: transcript.ReasonProviderBuiltin,
		}),
	))

	got, ok := st.Receipt("r1")
	require.True(t, ok)
	assert.Equal(t, transcript.PromptStatusSettled, got.Status)
	assert.True(t, got.Consumed)
	assert.Equal(t, transcript.ReasonProviderBuiltin, got.Reason)
}

func carriedPrompts(t *testing.T) transcript.State {
	t.Helper()
	msg := func(
		requestID,
		runnerID,
		turnID string,
	) transcript.Row {
		return row(t, transcript.KindUserMessage, turnID, transcript.UserMessage{
			RequestID: requestID, Text: requestID, Origin: transcript.OriginCrowbar, RunnerID: runnerID,
		})
	}
	return transcript.Fold("c1", sequenced(t,
		msg("r1", "run-1", "T1"),
		msg("r2", "run-2", "T2"),
		msg("r3", "run-1", "T3"),
		row(t, transcript.KindTurnStarted, "T3", transcript.TurnStarted{RequestID: "r3"}),
		msg("r4", "", "T4"),
	))
}

func settled(
	t *testing.T,
	rows []transcript.Row,
) (out []transcript.PromptSettled) {
	t.Helper()
	out = make([]transcript.PromptSettled, 0, len(rows))
	for _, r := range rows {
		body, err := transcript.DecodeBody[transcript.PromptSettled](r)
		require.NoError(t, err)
		out = append(out, body)
	}
	return out
}

func TestPrompt_RunsTheCommandItWasSentAs(t *testing.T) {
	cases := map[string]struct {
		prompt transcript.Prompt
		runs   bool
	}{
		"the command":            {transcript.Prompt{Text: "/shrink"}, true},
		"with arguments":         {transcript.Prompt{Text: " /shrink keep the tests"}, true},
		"arguments on new lines": {transcript.Prompt{Text: "/shrink\nkeep the tests"}, true},
		"what was dispatched":    {transcript.Prompt{Text: "shrink", Dispatch: "/shrink"}, true},
		"an escaped dispatch":    {transcript.Prompt{Text: "/shrink", Dispatch: "\\/shrink"}, false},
		"a longer command":       {transcript.Prompt{Text: "/shrinkwrap"}, false},
		"words about it":         {transcript.Prompt{Text: "why did /shrink run?"}, false},
	}
	for name, c := range cases {
		assert.Equal(t, c.runs, c.prompt.Runs("/shrink"), name)
	}
	assert.False(t, transcript.Prompt{Text: "hello"}.Runs(""), "no command declared, nothing runs it")
}

func TestSettle_SettlesOnlyThePendingPromptsItSelects(t *testing.T) {
	st := carriedPrompts(t)
	first := func(p transcript.Prompt) bool { return p.RequestID == "r1" || p.RequestID == "r3" }

	rows, err := transcript.SettleConsumed(st, first, transcript.ReasonProviderBuiltin)
	require.NoError(t, err)
	assert.Equal(t, []transcript.PromptSettled{{RequestID: "r1", Consumed: true, Reason: "provider_builtin"}},
		settled(t, rows), "r3 is delivered")
}

func TestSettleCarried_SettlesOnlyWhatThatRunnerCarries(t *testing.T) {
	st := carriedPrompts(t)

	rows, err := transcript.SettleCarried(st, "run-1", transcript.ReasonRunnerExited)
	require.NoError(t, err)
	assert.Equal(t, []transcript.PromptSettled{{RequestID: "r1", Reason: "runner_exited"}}, settled(t, rows))

	none, err := transcript.SettleCarried(st, "run-9", transcript.ReasonRunnerExited)
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestSettleOvertaken_SettlesOnlyTheTypedPromptsThatRunnerCarries(t *testing.T) {
	msg := func(
		requestID,
		runnerID,
		delivery string,
	) transcript.Row {
		return row(t, transcript.KindUserMessage, "T-"+requestID, transcript.UserMessage{
			RequestID: requestID, Text: requestID, Origin: transcript.OriginCrowbar, RunnerID: runnerID, Delivery: delivery,
		})
	}
	st := transcript.Fold("c1", sequenced(t,
		msg("typed", "run-1", transcript.DeliveryType),
		msg("restart", "run-1", transcript.DeliveryRestart),
		msg("elsewhere", "run-2", transcript.DeliveryType),
	))

	rows, err := transcript.SettleOvertaken(st, "run-1")
	require.NoError(t, err)
	assert.Equal(t, []transcript.PromptSettled{{RequestID: "typed", Reason: "not_acknowledged"}}, settled(t, rows),
		"a launch is not handed to the composer the other prompt came through")
}

func TestSettleOrphaned_SettlesPromptsWhoseCarrierIsNotLive(t *testing.T) {
	st := carriedPrompts(t)
	live := func(runnerID string) bool { return runnerID == "run-1" }

	rows, err := transcript.SettleOrphaned(st, live)
	require.NoError(t, err)
	assert.Equal(t, []transcript.PromptSettled{{RequestID: "r2", Reason: "runner_exited"}}, settled(t, rows),
		"run-1 is live, and a prompt with no carrier is never orphaned")
}
