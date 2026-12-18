package start_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/start"
	threadstate "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func TestStartReady_ReadiesAPendingThread(t *testing.T) {
	h := fixture.Open(t)
	h.CreateIn(t, threadstate.Pending)

	got, err := h.Records.Apply(t.Context(), start.Ready{ThreadID: fixture.ThreadID})

	require.NoError(t, err)
	assert.Equal(t, threadstate.Ready, got.State)
}

func TestStartReady_RefusesAThreadThatIsNotPending(t *testing.T) {
	for name, from := range map[string]string{
		"ready":  threadstate.Ready,
		"failed": threadstate.Failed,
	} {
		t.Run(name, func(t *testing.T) {
			h := fixture.Open(t)
			h.CreateIn(t, from)

			_, err := h.Records.Apply(t.Context(), start.Ready{ThreadID: fixture.ThreadID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}

func TestStartReady_RequiresAThread(t *testing.T) {
	h := fixture.Open(t)

	_, err := h.Records.Apply(t.Context(), start.Ready{ThreadID: "missing"})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
