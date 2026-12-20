package relay_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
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
			w := world.New(t, tc.provider)
			w.API.Links[world.RunnerOne] = true
			w.IdleComposer(t)

			got, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.NoError(t, err)
			assert.Equal(t, []map[string]string{{"session_id": "", "cwd": "/work", "text": "hello"}}, w.API.Pushed)
			assert.Equal(t, world.RunnerOne, got.RunnerID)
			assert.Empty(t, w.Term.Writes)
			assert.Empty(t, w.Spawner.Inputs)
			assert.Equal(t, prompt.DeliveryAPI, w.Pending(t).Delivery)
		})
	}
}

func TestSendPushesTheBoundSession(t *testing.T) {
	w := world.New(t, "codex")
	w.API.Links[world.RunnerOne] = true
	w.Append(t, ledger.KindSessionBound, "", session.SessionBound{
		Provider: "codex", SessionID: "s-9", Cause: runner.CauseAssigned,
	})

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	require.Len(t, w.API.Pushed, 1)
	assert.Equal(t, "s-9", w.API.Pushed[0]["session_id"])
}

func TestSendPushFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
		lost   int
	}{
		{"a lost world.Session", protocol.ErrApidriverSessionLost, submission.ErrSessionLost, prompt.ReasonSessionLost, 1},
		{"an unknown failure", assert.AnError, submission.ErrOutcomeUnknown, prompt.ReasonDeliveryFailed, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "codex")
			w.API.Links[world.RunnerOne] = true
			w.API.Err = tc.err

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.Pending(t)
			assert.Equal(t, prompt.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
			assert.Len(t, w.Losses.Lost, tc.lost)
		})
	}
}

func TestSendRestartsInsteadOfPushingWhenTheSelectionNeedsARestart(t *testing.T) {
	w := world.New(t, "claude")
	w.API.Links[world.RunnerOne] = true
	record := w.Records.Rows[world.ThreadID]
	record.Model = "opus"
	w.Records.Rows[world.ThreadID] = record

	_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

	require.NoError(t, err)
	assert.Empty(t, w.API.Pushed)
	assert.Len(t, w.Spawner.Inputs, 1)
}
