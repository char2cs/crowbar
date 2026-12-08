package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func (h harness) createIn(
	t *testing.T,
	state string,
) {
	t.Helper()
	_, err := h.records.Apply(t.Context(), thread.RecordCreate{ID: threadID, SpaceID: spaceID, State: state})
	require.NoError(t, err)
}

func TestStartReady_ReadiesAPendingThread(t *testing.T) {
	h := open(t)
	h.createIn(t, thread.StatePending)

	got, err := h.records.Apply(t.Context(), thread.StartReady{ThreadID: threadID})

	require.NoError(t, err)
	assert.Equal(t, thread.StateReady, got.State)
}

func TestStartReady_RefusesAThreadThatIsNotPending(t *testing.T) {
	for name, from := range map[string]string{
		"ready":  thread.StateReady,
		"failed": thread.StateFailed,
	} {
		t.Run(name, func(t *testing.T) {
			h := open(t)
			h.createIn(t, from)

			_, err := h.records.Apply(t.Context(), thread.StartReady{ThreadID: threadID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}

func TestStartReady_RequiresAThread(t *testing.T) {
	h := open(t)

	_, err := h.records.Apply(t.Context(), thread.StartReady{ThreadID: "missing"})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
