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
		setup    func(*world, *testing.T)
		delivery string
	}{
		{"typed", "claude", (*world).idleComposer, ledger.DeliveryType},
		{"api", "codex", (*world).apiConnected, ledger.DeliveryAPI},
		{"restart", "claude", (*world).untouched, ledger.DeliveryRestart},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, tc.provider)
			tc.setup(w, t)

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
