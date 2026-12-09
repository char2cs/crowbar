package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestSendTypedFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
	}{
		{"a vanished session", port.ErrTerminalSessionNotFound, prompt.ErrSessionUnavailable, ledger.ReasonDeliveryFailed},
		{"an unknown failure", assert.AnError, prompt.ErrOutcomeUnknown, ledger.ReasonDeliveryFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			w.term.err = tc.err

			_, err := w.prompt.Send(t.Context(), threadID, "hello", requestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.pending(t)
			assert.Equal(t, ledger.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
		})
	}
}
