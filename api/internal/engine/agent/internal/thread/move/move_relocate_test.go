package move_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/move"
)

func TestMoveRelocate_SetsTheCwd(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, fixture.ThreadID, fixture.SpaceID)

	got, err := h.Records.Apply(t.Context(), move.MoveRelocate{ThreadID: fixture.ThreadID, Cwd: "/elsewhere"})

	require.NoError(t, err)
	assert.Equal(t, "/elsewhere", got.Cwd)
}

func TestMoveRelocate_Refusals(t *testing.T) {
	for name, command := range map[string]move.MoveRelocate{
		"needs a directory": {ThreadID: fixture.ThreadID},
		"needs a thread":    {ThreadID: "missing", Cwd: "/elsewhere"},
	} {
		t.Run(name, func(t *testing.T) {
			h := fixture.Open(t)
			h.Create(t, fixture.ThreadID, fixture.SpaceID)

			_, err := h.Records.Apply(t.Context(), command)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
