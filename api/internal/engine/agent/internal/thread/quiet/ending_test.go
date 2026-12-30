package quiet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

func TestJudgeOf_SaysWhyAQuietChatEnded(t *testing.T) {
	later := step{kind: ledgerrow.KindUserMessage, turn: "T2", at: 100, body: ledgerprompt.UserMessage{
		RequestID: "r2", Text: "more", Origin: ledgerprompt.OriginCrowbar, RunnerID: "run-1",
	}}
	lost := func(reason string) []step {
		return append(done(), later, step{kind: ledgerrow.KindPromptSettled, body: ledgerprompt.Settled{RequestID: "r2", Reason: reason}})
	}
	tests := []struct {
		name   string
		world  world
		end    background.End
		reason string
	}{
		{name: "it finished", world: world{record: ready(), steps: done()}, end: background.EndDone},
		{name: "a person or stop", world: world{record: ready(), steps: after(ended(turn.StatusInterrupted, turn.ReasonStopped))}, end: background.EndStopped},
		{name: "the person pressed escape", world: world{record: ready(), steps: after(ended(turn.StatusInterrupted, ""))}, end: background.EndStopped},
		{name: "the time limit", world: world{record: ready(), steps: after(ended(turn.StatusInterrupted, turn.ReasonTimedOut))}, end: background.EndTimedOut},
		{name: "the extension was switched off", world: world{record: ready(), steps: after(ended(turn.StatusInterrupted, turn.ReasonExtensionOff))}, end: background.EndInterrupted},
		{name: "Crowbar was killed", world: world{record: ready(), steps: after(ended(turn.StatusInterrupted, "daemon_restart"), gone("daemon_restart", 0))}, end: background.EndInterrupted},
		{name: "Crowbar was restarted", world: world{record: ready(), steps: after(ended(turn.StatusInterrupted, "runner_exited"), gone("daemon_restart", 0))}, end: background.EndInterrupted},
		{
			name:  "the agent's program crashed",
			world: world{record: ready(), steps: after(ended(turn.StatusInterrupted, "runner_exited"), gone("exited", 3))},
			end:   background.EndFailed, reason: "The agent's program ended before it was done (exit code 3).",
		},
		{
			name:  "Crowbar was restarted while only a helper worked",
			world: world{record: ready(), steps: after(helper(), ended(turn.StatusDone, ""), gone("daemon_restart", 0))},
			end:   background.EndInterrupted,
		},
		{
			name:  "the agent's program ended with a command it had left running",
			world: world{record: ready(), steps: after(command(), ended(turn.StatusDone, ""), gone("exited", 0))},
			end:   background.EndFailed, reason: "The agent's program ended before it was done (exit code 0).",
		},
		{
			name:  "Crowbar was restarted with a command left running",
			world: world{record: ready(), steps: after(command(), ended(turn.StatusDone, ""), gone("daemon_restart", 0))},
			end:   background.EndInterrupted,
		},
		{
			name:  "the provider is at its limit",
			world: world{record: ready(), steps: after(failed(turn.Failed{Reason: turn.ReasonTurnFailed, Detail: "limit until 15:00", Kind: "limit"}))},
			end:   background.EndLimit, reason: "limit until 15:00",
		},
		{
			name:  "it failed, in the provider's words",
			world: world{record: ready(), steps: after(failed(turn.Failed{Reason: turn.ReasonTurnFailed, Detail: "not signed in", Kind: "auth"}))},
			end:   background.EndFailed, reason: "not signed in",
		},
		{
			name:  "the chat could not be started",
			world: world{record: record.Record{State: record.StateFailed, Reason: "no such agent", Prompt: "go"}},
			end:   background.EndFailed, reason: "no such agent",
		},
		{
			name:  "a message never arrived",
			world: world{record: ready(), steps: lost(ledgerprompt.ReasonDeliveryFailed)},
			end:   background.EndFailed, reason: "The message did not reach the agent.",
		},
		{
			name:  "a message the person took back",
			world: world{record: ready(), steps: lost(ledgerprompt.ReasonRetracted)},
			end:   background.EndStopped,
		},
		{
			name:  "Crowbar stopped before the first message was sent",
			world: world{record: ready()},
			end:   background.EndInterrupted, reason: "Crowbar stopped before the message was sent.",
		},
		{name: "a chat nothing was asked of", world: world{record: record.Record{State: record.StateReady}}, end: background.EndNone},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := judge(t, tc.world).Of(t.Context(), threadID)

			require.NoError(t, err)
			require.Equal(t, background.StateQuiet, got.State)
			assert.Equal(t, tc.end, got.End)
			assert.Equal(t, tc.reason, got.Reason)
		})
	}
}
