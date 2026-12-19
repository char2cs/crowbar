package prompt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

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
		{"the runner is stopped instead", false, []string{agent.ExitStopped}, []string{runnerOne}},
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

func TestRetractOfAnAlreadyRetractedPromptConflicts(t *testing.T) {
	w := newWorld(t, "claude")
	queued(t, w, ledger.DeliveryRestart)
	_, err := w.prompt.Retract(t.Context(), threadID, requestA)
	require.NoError(t, err)

	_, err = w.prompt.Retract(t.Context(), threadID, requestA)

	require.ErrorIs(t, err, problem.ErrConflict)
}
