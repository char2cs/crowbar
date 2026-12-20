package starter_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartReady_ReadiesAPendingThread(t *testing.T) {
	h := fixture.Open(t)
	h.CreateIn(t, record.StatePending)

	got, err := h.Records.Apply(t.Context(), starter.Ready{ThreadID: fixture.ThreadID})

	require.NoError(t, err)
	assert.Equal(t, record.StateReady, got.State)
}

func TestStartReady_RefusesAThreadThatIsNotPending(t *testing.T) {
	for name, from := range map[string]string{
		"ready":  record.StateReady,
		"failed": record.StateFailed,
	} {
		t.Run(name, func(t *testing.T) {
			h := fixture.Open(t)
			h.CreateIn(t, from)

			_, err := h.Records.Apply(t.Context(), starter.Ready{ThreadID: fixture.ThreadID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}

func TestStartReady_RequiresAThread(t *testing.T) {
	h := fixture.Open(t)

	_, err := h.Records.Apply(t.Context(), starter.Ready{ThreadID: "missing"})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
