package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestMoveRelocate_SetsTheCwd(t *testing.T) {
	h := open(t)
	h.create(t, threadID, spaceID)

	got, err := h.records.Apply(t.Context(), thread.MoveRelocate{ThreadID: threadID, Cwd: "/elsewhere"})

	require.NoError(t, err)
	assert.Equal(t, "/elsewhere", got.Cwd)
}

func TestMoveRelocate_Refusals(t *testing.T) {
	for name, command := range map[string]thread.MoveRelocate{
		"needs a directory": {ThreadID: threadID},
		"needs a thread":    {ThreadID: "missing", Cwd: "/elsewhere"},
	} {
		t.Run(name, func(t *testing.T) {
			h := open(t)
			h.create(t, threadID, spaceID)

			_, err := h.records.Apply(t.Context(), command)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
