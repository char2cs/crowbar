package carrier_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestSendRestartFailureSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		want   error
		reason string
	}{
		{"the provider refuses the world.Session", submission.ErrSpawnRefused, submission.ErrSessionLost, prompt.ReasonSessionLost},
		{"the command is missing", port.ErrTerminalCommandNotFound, port.ErrTerminalCommandNotFound, prompt.ReasonDeliveryFailed},
		{"an unknown failure", assert.AnError, submission.ErrOutcomeUnknown, prompt.ReasonDeliveryFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.Spawner.Err = tc.err

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			require.ErrorIs(t, err, tc.want)
			settled := w.Pending(t)
			assert.Equal(t, prompt.PromptStatusSettled, settled.Status)
			assert.Equal(t, tc.reason, settled.Reason)
		})
	}
}
