package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestFailMark_FailsAThreadThatHasNotFailed(t *testing.T) {
	for name, from := range map[string]string{
		"pending": thread.StatePending,
		"ready":   thread.StateReady,
		"legacy":  "",
	} {
		t.Run(name, func(t *testing.T) {
			h := open(t)
			h.createIn(t, from)

			got, err := h.records.Apply(t.Context(), thread.FailMark{ThreadID: threadID, Reason: "boom"})

			require.NoError(t, err)
			assert.Equal(t, thread.StateFailed, got.State)
			assert.Equal(t, "boom", got.Reason)
		})
	}
}

func TestFailMark_RefusesAFailedThread(t *testing.T) {
	h := open(t)
	h.createIn(t, thread.StateFailed)

	_, err := h.records.Apply(t.Context(), thread.FailMark{ThreadID: threadID})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
