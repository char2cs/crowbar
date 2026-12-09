package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestSendRestartFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
	}{
		{"the provider refuses the session", prompt.ErrSpawnRefused, prompt.ErrSessionLost, ledger.ReasonSessionLost},
		{"the command is missing", port.ErrTerminalCommandNotFound, port.ErrTerminalCommandNotFound, ledger.ReasonDeliveryFailed},
		{"an unknown failure", assert.AnError, prompt.ErrOutcomeUnknown, ledger.ReasonDeliveryFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.spawner.err = tc.err

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.pending(t)
			assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
		})
	}
}

func TestSendRestartWithAReplacementThatHasNoDeliveryIdentityIsUncertain(t *testing.T) {
	w := newWorld(t, "claude")
	w.spawner.session = ""

	_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.ErrorIs(t, err, prompt.ErrOutcomeUnknown)
	assert.Equal(t, ledger.PromptStatusSettled, w.pending(t).Status)
}

func TestSendRestartWithAReplacementOverAPIIsDelivered(t *testing.T) {
	w := newWorld(t, "claude")
	w.spawner.session = ""
	w.spawner.viaAPI = true

	got, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

	require.NoError(t, err)
	assert.NotEmpty(t, got.RunnerID)
	assert.Empty(t, got.TerminalSessionID)
}
