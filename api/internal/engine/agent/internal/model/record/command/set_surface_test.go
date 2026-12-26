package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

func TestRecordSetSurface(t *testing.T) {
	h := open(t)
	h.Create(t, threadID, spaceID)
	for _, surface := range []string{"terminal", "chat", ""} {
		t.Run(surface, func(t *testing.T) {
			got, err := h.Records.Apply(t.Context(), command.SetSurface{ThreadID: threadID, Surface: surface})

			require.NoError(t, err)
			assert.Equal(t, surface, got.Surface)
		})
	}
}

func TestRecordSetSurface_RejectsAnUnknownSurface(t *testing.T) {
	h := open(t)
	h.Create(t, threadID, spaceID)

	_, err := h.Records.Apply(t.Context(), command.SetSurface{ThreadID: threadID, Surface: "voice"})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
