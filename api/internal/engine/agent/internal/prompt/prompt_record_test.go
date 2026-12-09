package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

func TestSendIsRefusedWhileAMoveIsReady(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)
	w.append(t, ledger.KindMove, "", ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "f2"})

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, prompt.ErrMoving)
	assert.Empty(t, w.term.writes)
	assert.Empty(t, w.spawner.inputs)
}

func TestSendRecordsTheTextTheCarrierAndTheDeliveryOfEachRoute(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		setup    func(*testing.T, *world)
		delivery string
	}{
		{"typed", "claude", func(t *testing.T, w *world) {
			t.Helper()
			w.idleComposer(t)
		}, ledger.DeliveryType},
		{"api", "codex", func(_ *testing.T, w *world) { w.api.connected[runnerOne] = true }, ledger.DeliveryAPI},
		{"restart", "claude", func(*testing.T, *world) {}, ledger.DeliveryRestart},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, tc.provider)
			tc.setup(t, w)

			got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			recorded := w.pending(t)
			assert.Equal(t, "hello", recorded.Text)
			assert.Equal(t, tc.delivery, recorded.Delivery)
			assert.Equal(t, got.RunnerID, recorded.RunnerID)
			assert.Equal(t, ledger.PromptStatusPending, recorded.Status)
		})
	}
}
