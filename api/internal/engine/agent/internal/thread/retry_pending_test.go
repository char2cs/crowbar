package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestRetryPending_ReturnsAFailedThreadToPending(t *testing.T) {
	h := open(t)
	h.createIn(t, thread.StateFailed)

	got, err := h.records.Apply(t.Context(), thread.RetryPending{ThreadID: threadID})

	require.NoError(t, err)
	assert.Equal(t, thread.StatePending, got.State)
}

func TestRetryPending_RefusesAThreadThatDidNotFail(t *testing.T) {
	for name, from := range map[string]string{
		"pending": thread.StatePending,
		"ready":   thread.StateReady,
	} {
		t.Run(name, func(t *testing.T) {
			h := open(t)
			h.createIn(t, from)

			_, err := h.records.Apply(t.Context(), thread.RetryPending{ThreadID: threadID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
