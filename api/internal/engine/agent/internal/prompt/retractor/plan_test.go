package retractor_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retract"
)

func TestRetractOfAnUnknownPromptIsNotFound(t *testing.T) {
	w := world.New(t, "claude")

	_, err := w.Prompt.Retract(t.Context(), world.ThreadID, world.RequestA)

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
		{"the runner is stopped instead", false, []string{agent.ExitStopped}, []string{world.RunnerOne}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Interrupts.OK = tc.interrupted
			queued(t, w, prompt.DeliveryType)
			took(t, w)

			got, err := w.Prompt.Retract(t.Context(), world.ThreadID, world.RequestA)

			require.NoError(t, err)
			assert.Equal(t, retract.Result{State: retract.OutcomeInterrupted, Text: "rename it"}, got)
			assert.Equal(t, tc.marked, w.Endings.Marked)
			assert.Equal(t, tc.ended, w.Endings.Ended)
			_, running := w.State(t).RunningTurn()
			assert.False(t, running)
		})
	}
}

func TestRetractOfASettledPromptWhoseTurnClosedConflicts(t *testing.T) {
	w := world.New(t, "claude")
	queued(t, w, prompt.DeliveryType)
	took(t, w)
	ended, err := prompt.EndTurn(w.State(t), prompt.TurnStatusDone, "")
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), world.ThreadID, ended...)
	require.NoError(t, err)

	_, err = w.Prompt.Retract(t.Context(), world.ThreadID, world.RequestA)

	require.ErrorIs(t, err, problem.ErrConflict)
}

func TestRetractOfAnAlreadyRetractedPromptConflicts(t *testing.T) {
	w := world.New(t, "claude")
	queued(t, w, prompt.DeliveryRestart)
	_, err := w.Prompt.Retract(t.Context(), world.ThreadID, world.RequestA)
	require.NoError(t, err)

	_, err = w.Prompt.Retract(t.Context(), world.ThreadID, world.RequestA)

	require.ErrorIs(t, err, problem.ErrConflict)
}
