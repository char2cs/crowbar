package retractor_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetractorRetract_TakesBackAPromptThatNoProviderHolds(t *testing.T) {
	w := newWorld()
	w.queued(t, prompt.DeliveryRestart)

	got, err := w.retractor.Retract(t.Context(), threadID, requestID, "tb1")

	require.NoError(t, err)
	assert.Equal(t, retractor.Result{State: retractor.OutcomeRetracted, Text: "rename it"}, got)
	settled, ok := w.state(t).Receipt(requestID)
	require.True(t, ok)
	assert.Equal(t, prompt.StatusSettled, settled.Status)
	assert.Equal(t, prompt.ReasonRetracted, settled.Reason)
	assert.Equal(t, []string{model.AgentExitRetracted}, w.marked)
	assert.Equal(t, []string{runnerID}, w.ended)
}

func TestRetractorRetract_RefusesAPromptTheProviderAlreadyHolds(t *testing.T) {
	cases := []struct {
		name      string
		delivery  string
		connected bool
	}{
		{"typed", prompt.DeliveryType, false},
		{"pushed over api", prompt.DeliveryAPI, false},
		{"restarted onto an api connection", prompt.DeliveryRestart, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld()
			w.connected = tc.connected
			w.queued(t, tc.delivery)

			_, err := w.retractor.Retract(t.Context(), threadID, requestID, "tb1")

			require.ErrorIs(t, err, submission.ErrWithProvider)
			pending, ok := w.state(t).Receipt(requestID)
			require.True(t, ok)
			assert.Equal(t, prompt.StatusPending, pending.Status)
			assert.Empty(t, w.marked)
		})
	}
}
