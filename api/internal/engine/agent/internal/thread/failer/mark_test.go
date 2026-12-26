package failer_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/failer"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

func TestMark_FailsAThreadThatHasNotFailed(t *testing.T) {
	for name, from := range map[string]string{
		"pending": record.StatePending,
		"ready":   record.StateReady,
		"legacy":  "",
	} {
		t.Run(name, func(t *testing.T) {
			records := newMemory(record.Record{ID: threadID, State: from})

			got, err := records.Apply(t.Context(), failer.Mark{ThreadID: threadID, Reason: "boom"})

			require.NoError(t, err)
			assert.Equal(t, record.StateFailed, got.State)
			assert.Equal(t, "boom", got.Reason)
		})
	}
}

func TestMark_RefusesAFailedThread(t *testing.T) {
	records := newMemory(record.Record{ID: threadID, State: record.StateFailed})

	_, err := records.Apply(t.Context(), failer.Mark{ThreadID: threadID})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
