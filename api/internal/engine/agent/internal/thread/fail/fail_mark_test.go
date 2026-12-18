package fail_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fail"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func TestFailMark_FailsAThreadThatHasNotFailed(t *testing.T) {
	for name, from := range map[string]string{
		"pending": state.Pending,
		"ready":   state.Ready,
		"legacy":  "",
	} {
		t.Run(name, func(t *testing.T) {
			h := fixture.Open(t)
			h.CreateIn(t, from)

			got, err := h.Records.Apply(t.Context(), fail.Mark{ThreadID: fixture.ThreadID, Reason: "boom"})

			require.NoError(t, err)
			assert.Equal(t, state.Failed, got.State)
			assert.Equal(t, "boom", got.Reason)
		})
	}
}

func TestFailMark_RefusesAFailedThread(t *testing.T) {
	h := fixture.Open(t)
	h.CreateIn(t, state.Failed)

	_, err := h.Records.Apply(t.Context(), fail.Mark{ThreadID: fixture.ThreadID})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
