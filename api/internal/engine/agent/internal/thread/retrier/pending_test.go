package retrier_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/retry"
)

func TestRetryPending_ReturnsAFailedThreadToPending(t *testing.T) {
	h := fixture.Open(t)
	h.CreateIn(t, record.StateFailed)

	got, err := h.Records.Apply(t.Context(), retry.Pending{ThreadID: fixture.ThreadID})

	require.NoError(t, err)
	assert.Equal(t, record.StatePending, got.State)
}

func TestRetryPending_RefusesAThreadThatDidNotFail(t *testing.T) {
	for name, from := range map[string]string{
		"pending": record.StatePending,
		"ready":   record.StateReady,
	} {
		t.Run(name, func(t *testing.T) {
			h := fixture.Open(t)
			h.CreateIn(t, from)

			_, err := h.Records.Apply(t.Context(), retry.Pending{ThreadID: fixture.ThreadID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
