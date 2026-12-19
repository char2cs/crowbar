package retract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func queued(
	t *testing.T,
	w *world.World,
	delivery string,
) {
	t.Helper()
	w.Append(t, ledger.KindUserMessage, "U-1", ledger.UserMessage{
		RequestID: world.RequestA, Text: "rename it", Origin: ledger.OriginCrowbar, Delivery: delivery, RunnerID: world.RunnerOne,
	})
}

func took(
	t *testing.T,
	w *world.World,
) {
	t.Helper()
	w.Append(t, ledger.KindTurnStarted, "T-1", ledger.TurnStarted{RequestID: world.RequestA, RunnerID: world.RunnerOne, Provider: "claude"})
}

func TestRetractTakesBackAPromptThatNoProviderHolds(t *testing.T) {
	w := world.New(t, "claude")
	queued(t, w, ledger.DeliveryRestart)

	got, err := w.Prompt.Retract(t.Context(), world.ThreadID, world.RequestA)

	require.NoError(t, err)
	assert.Equal(t, retract.Result{State: retract.OutcomeRetracted, Text: "rename it"}, got)
	settled := w.Pending(t)
	assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
	assert.Equal(t, ledger.ReasonRetracted, settled.Reason)
	assert.Equal(t, []string{domain.AgentExitRetracted}, w.Endings.Marked)
	assert.Equal(t, []string{world.RunnerOne}, w.Endings.Ended)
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
			w := world.New(t, "claude")
			w.API.Links[world.RunnerOne] = tc.api
			queued(t, w, tc.delivery)

			_, err := w.Prompt.Retract(t.Context(), world.ThreadID, world.RequestA)

			require.ErrorIs(t, err, refusal.ErrWithProvider)
			assert.Equal(t, ledger.PromptStatusPending, w.Pending(t).Status)
			assert.Empty(t, w.Endings.Marked)
		})
	}
}
