package retry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/retry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func TestRetryPending_ReturnsAFailedThreadToPending(t *testing.T) {
	h := fixture.Open(t)
	h.CreateIn(t, state.Failed)

	got, err := h.Records.Apply(t.Context(), retry.RetryPending{ThreadID: fixture.ThreadID})

	require.NoError(t, err)
	assert.Equal(t, state.Pending, got.State)
}

func TestRetryPending_RefusesAThreadThatDidNotFail(t *testing.T) {
	for name, from := range map[string]string{
		"pending": state.Pending,
		"ready":   state.Ready,
	} {
		t.Run(name, func(t *testing.T) {
			h := fixture.Open(t)
			h.CreateIn(t, from)

			_, err := h.Records.Apply(t.Context(), retry.RetryPending{ThreadID: fixture.ThreadID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
