package failer_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/failer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFailMark_FailsAThreadThatHasNotFailed(t *testing.T) {
	for name, from := range map[string]string{
		"pending": record.StatePending,
		"ready":   record.StateReady,
		"legacy":  "",
	} {
		t.Run(name, func(t *testing.T) {
			h := fixture.Open(t)
			h.CreateIn(t, from)

			got, err := h.Records.Apply(t.Context(), failer.Mark{ThreadID: fixture.ThreadID, Reason: "boom"})

			require.NoError(t, err)
			assert.Equal(t, record.StateFailed, got.State)
			assert.Equal(t, "boom", got.Reason)
		})
	}
}

func TestFailMark_RefusesAFailedThread(t *testing.T) {
	h := fixture.Open(t)
	h.CreateIn(t, record.StateFailed)

	_, err := h.Records.Apply(t.Context(), failer.Mark{ThreadID: fixture.ThreadID})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
