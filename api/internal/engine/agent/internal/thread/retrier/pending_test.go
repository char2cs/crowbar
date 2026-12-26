package retrier_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/retrier"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

func TestPending_ReturnsAFailedThreadToPending(t *testing.T) {
	records := newMemory(record.Record{ID: threadID, State: record.StateFailed})

	got, err := records.Apply(t.Context(), retrier.Pending{ThreadID: threadID})

	require.NoError(t, err)
	assert.Equal(t, record.StatePending, got.State)
}

func TestPending_RefusesAThreadThatDidNotFail(t *testing.T) {
	for name, from := range map[string]string{
		"pending": record.StatePending,
		"ready":   record.StateReady,
	} {
		t.Run(name, func(t *testing.T) {
			records := newMemory(record.Record{ID: threadID, State: from})

			_, err := records.Apply(t.Context(), retrier.Pending{ThreadID: threadID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
