package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

func TestSendPushesOverAnOpenAPIConnection(t *testing.T) {
	cases := []struct {
		name     string
		provider string
	}{
		{"a provider that also types", "codex"},
		{"an api only provider", "hermes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, tc.provider)
			w.api.connected[runnerOne] = true
			w.idleComposer(t)

			got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.NoError(t, err)
			assert.Equal(t, []map[string]string{{"session_id": "", "cwd": "/work", "text": "hello"}}, w.api.pushed)
			assert.Equal(t, runnerOne, got.RunnerID)
			assert.Empty(t, w.term.writes)
			assert.Empty(t, w.spawner.inputs)
			assert.Equal(t, ledger.DeliveryAPI, w.pending(t).Delivery)
		})
	}
}

func TestSendPushesTheBoundSession(t *testing.T) {
	w := newWorld(t, "codex")
	w.api.connected[runnerOne] = true
	w.append(t, ledger.KindSessionBound, "", ledger.SessionBound{
		Provider: "codex", SessionID: "s-9", Cause: ledger.CauseAssigned,
	})

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	require.Len(t, w.api.pushed, 1)
	assert.Equal(t, "s-9", w.api.pushed[0]["session_id"])
}

func TestSendPushFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
		lost   int
	}{
		{"a lost session", protocol.ErrApidriverSessionLost, prompt.ErrSessionLost, ledger.ReasonSessionLost, 1},
		{"an unknown failure", assert.AnError, prompt.ErrOutcomeUnknown, ledger.ReasonDeliveryFailed, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "codex")
			w.api.connected[runnerOne] = true
			w.api.err = tc.err

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.pending(t)
			assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
			assert.Len(t, w.losses.lost, tc.lost)
		})
	}
}

func TestSendRestartsInsteadOfPushingWhenTheSelectionNeedsARestart(t *testing.T) {
	w := newWorld(t, "claude")
	w.api.connected[runnerOne] = true
	record := w.records.rows[threadID]
	record.Model = "opus"
	w.records.rows[threadID] = record

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.Empty(t, w.api.pushed)
	assert.Len(t, w.spawner.inputs, 1)
}
