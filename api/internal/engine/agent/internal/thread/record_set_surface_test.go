package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestRecordSetSurface(t *testing.T) {
	h := open(t)
	h.create(t, threadID, spaceID)
	for _, surface := range []string{"terminal", "chat", ""} {
		t.Run(surface, func(t *testing.T) {
			got, err := h.records.Apply(t.Context(), thread.RecordSetSurface{ThreadID: threadID, Surface: surface})

			require.NoError(t, err)
			assert.Equal(t, surface, got.Surface)
		})
	}
}

func TestRecordSetSurface_RejectsAnUnknownSurface(t *testing.T) {
	h := open(t)
	h.create(t, threadID, spaceID)

	_, err := h.records.Apply(t.Context(), thread.RecordSetSurface{ThreadID: threadID, Surface: "voice"})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
