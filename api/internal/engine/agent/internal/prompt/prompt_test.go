package prompt_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSendRecordsTheTextTheCarrierAndTheDeliveryOfEachRoute(t *testing.T) {
	cases := []struct {
		name     string
		provider string
		setup    func(*world.World, *testing.T)
		delivery string
	}{
		{"typed", "claude", (*world.World).IdleComposer, prompt.DeliveryType},
		{"api", "codex", (*world.World).APIConnected, prompt.DeliveryAPI},
		{"restart", "claude", (*world.World).Untouched, prompt.DeliveryRestart},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, tc.provider)
			tc.setup(w, t)

			got, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.NoError(t, err)
			recorded := w.Pending(t)
			assert.Equal(t, "hello", recorded.Text)
			assert.Equal(t, tc.delivery, recorded.Delivery)
			assert.Equal(t, got.RunnerID, recorded.RunnerID)
			assert.Equal(t, prompt.PromptStatusPending, recorded.Status)
		})
	}
}

func TestSendOfAnUnknownThreadFails(t *testing.T) {
	w := world.New(t, "claude")

	_, err := w.Prompt.Send(t.Context(), "gone", "hello", world.RequestA)

	require.ErrorIs(t, err, record.ErrDeleted)
}

func TestSendRejectsARequestThatIsNotWellFormed(t *testing.T) {
	cases := []struct {
		name      string
		text      string
		requestID string
	}{
		{"empty text", "", world.RequestA},
		{"blank text", " \n\t", world.RequestA},
		{"oversized text", strings.Repeat("a", 64*1024+1), world.RequestA},
		{"a NUL byte", "a\x00b", world.RequestA},
		{"a request id that is not a UUID", "hello", "not-a-uuid"},
		{"a missing request id", "hello", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, tc.text, tc.requestID)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, w.Term.Writes)
			assert.Empty(t, w.Spawner.Inputs)
		})
	}
}
