package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func queued(
	t *testing.T,
	w *world,
	delivery string,
) {
	t.Helper()
	w.append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: requestA, Text: "rename it", Origin: ledger.OriginCrowbar, Delivery: delivery, RunnerID: runnerOne,
	})
}

func took(
	t *testing.T,
	w *world,
) {
	t.Helper()
	w.append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RequestID: requestA, RunnerID: runnerOne, Provider: "claude"})
}

func TestRetractTakesBackAPromptThatNoProviderHolds(t *testing.T) {
	w := newWorld(t, "claude")
	queued(t, w, ledger.DeliveryRestart)

	got, err := w.prompt.Retract(t.Context(), threadID, requestA)

	require.NoError(t, err)
	assert.Equal(t, prompt.RetractResult{State: prompt.OutcomeRetracted, Text: "rename it"}, got)
	settled := w.pending(t)
	assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
	assert.Equal(t, ledger.ReasonRetracted, settled.Reason)
	assert.Equal(t, []string{domain.AgentExitRetracted}, w.endings.marked)
	assert.Equal(t, []string{runnerOne}, w.endings.ended)
}

func TestRetractRefusesAPromptTheProviderAlreadyHolds(t *testing.T) {
	cases := []struct {
		name     string
		delivery string
		api      bool
	}{
		{"typed", ledger.DeliveryType, false},
		{"pushed over api", ledger.DeliveryAPI, false},
		{"restarted onto an api connection", ledger.DeliveryRestart, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.api.connected[runnerOne] = tc.api
			queued(t, w, tc.delivery)

			_, err := w.prompt.Retract(t.Context(), threadID, requestA)

			require.ErrorIs(t, err, prompt.ErrWithProvider)
			assert.Equal(t, ledger.PromptStatusPending, w.pending(t).Status)
			assert.Empty(t, w.endings.marked)
		})
	}
}

func TestRetractOfAnUnknownPromptIsNotFound(t *testing.T) {
	w := newWorld(t, "claude")

	_, err := w.prompt.Retract(t.Context(), threadID, requestA)

	require.ErrorIs(t, err, problem.ErrNotFound)
}

func TestRetractInterruptsTheTurnOfADeliveredPrompt(t *testing.T) {
	cases := []struct {
		name        string
		interrupted bool
		marked      []string
		ended       []string
	}{
		{"the provider takes the interrupt", true, nil, nil},
		{"the runner is stopped instead", false, []string{domain.AgentExitStopped}, []string{runnerOne}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.interrupts.ok = tc.interrupted
			queued(t, w, ledger.DeliveryType)
			took(t, w)

			got, err := w.prompt.Retract(t.Context(), threadID, requestA)

			require.NoError(t, err)
			assert.Equal(t, prompt.RetractResult{State: prompt.OutcomeInterrupted, Text: "rename it"}, got)
			assert.Equal(t, tc.marked, w.endings.marked)
			assert.Equal(t, tc.ended, w.endings.ended)
			_, running := w.state(t).RunningTurn()
			assert.False(t, running)
		})
	}
}

func TestRetractOfASettledPromptWhoseTurnClosedConflicts(t *testing.T) {
	w := newWorld(t, "claude")
	queued(t, w, ledger.DeliveryType)
	took(t, w)
	ended, err := ledger.EndTurn(w.state(t), ledger.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, ended...)
	require.NoError(t, err)

	_, err = w.prompt.Retract(t.Context(), threadID, requestA)

	require.ErrorIs(t, err, problem.ErrConflict)
}
