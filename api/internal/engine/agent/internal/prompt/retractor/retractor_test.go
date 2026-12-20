package retractor_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retract"
)

func queued(
	t *testing.T,
	w *world.World,
	delivery string,
) {
	t.Helper()
	w.Append(t, ledger.KindUserMessage, "U-1", prompt.UserMessage{
		RequestID: world.RequestA, Text: "rename it", Origin: prompt.OriginCrowbar, Delivery: delivery, RunnerID: world.RunnerOne,
	})
}

func took(
	t *testing.T,
	w *world.World,
) {
	t.Helper()
	w.Append(t, ledger.KindTurnStarted, "T-1", session.TurnStarted{RequestID: world.RequestA, RunnerID: world.RunnerOne, Provider: "claude"})
}

func TestRetractTakesBackAPromptThatNoProviderHolds(t *testing.T) {
	w := world.New(t, "claude")
	queued(t, w, prompt.DeliveryRestart)

	got, err := w.Prompt.Retract(t.Context(), world.ThreadID, world.RequestA)

	require.NoError(t, err)
	assert.Equal(t, retract.Result{State: retract.OutcomeRetracted, Text: "rename it"}, got)
	settled := w.Pending(t)
	assert.Equal(t, prompt.PromptStatusSettled, settled.Status)
	assert.Equal(t, prompt.ReasonRetracted, settled.Reason)
	assert.Equal(t, []string{agent.ExitRetracted}, w.Endings.Marked)
	assert.Equal(t, []string{world.RunnerOne}, w.Endings.Ended)
}

func TestRetractRefusesAPromptTheProviderAlreadyHolds(t *testing.T) {
	cases := []struct {
		name     string
		delivery string
		api      bool
	}{
		{"typed", prompt.DeliveryType, false},
		{"pushed over api", prompt.DeliveryAPI, false},
		{"restarted onto an api connection", prompt.DeliveryRestart, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.API.Links[world.RunnerOne] = tc.api
			queued(t, w, tc.delivery)

			_, err := w.Prompt.Retract(t.Context(), world.ThreadID, world.RequestA)

			require.ErrorIs(t, err, submission.ErrWithProvider)
			assert.Equal(t, prompt.PromptStatusPending, w.Pending(t).Status)
			assert.Empty(t, w.Endings.Marked)
		})
	}
}
