package carrier_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCarrierLaunch_ASpawnFailureIsClassifiedBeforeItSettlesThePrompt(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"the provider refuses the session", submission.ErrSpawnRefused, submission.ErrSessionLost},
		{"the command is missing", port.ErrTerminalCommandNotFound, port.ErrTerminalCommandNotFound},
		{"an unknown failure", assert.AnError, submission.ErrOutcomeUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &calls{spawnErr: tc.err}

			_, err := launch(t, c)

			require.ErrorIs(t, err, tc.want)
			require.Len(t, c.failed, 1)
			assert.ErrorIs(t, c.failed[0], tc.want)
		})
	}
}
