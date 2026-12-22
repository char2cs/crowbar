package starter_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

func TestReady_ReadiesAPendingThread(t *testing.T) {
	records := newMemory(record.Record{ID: threadID, State: record.StatePending})

	got, err := records.Apply(t.Context(), starter.Ready{ThreadID: threadID})

	require.NoError(t, err)
	assert.Equal(t, record.StateReady, got.State)
}

func TestReady_RefusesAThreadThatIsNotPending(t *testing.T) {
	for name, from := range map[string]string{
		"ready":  record.StateReady,
		"failed": record.StateFailed,
	} {
		t.Run(name, func(t *testing.T) {
			records := newMemory(record.Record{ID: threadID, State: from})

			_, err := records.Apply(t.Context(), starter.Ready{ThreadID: threadID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}

func TestReady_RequiresAThread(t *testing.T) {
	records := newMemory()

	_, err := records.Apply(t.Context(), starter.Ready{ThreadID: "missing"})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
