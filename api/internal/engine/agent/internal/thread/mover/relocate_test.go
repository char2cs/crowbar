package mover_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/mover"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

func TestRelocate_SetsTheCwd(t *testing.T) {
	w := newWorld(record.StatePending)

	got, err := w.records.Apply(t.Context(), mover.Relocate{ThreadID: threadID, Cwd: "/elsewhere"})

	require.NoError(t, err)
	assert.Equal(t, "/elsewhere", got.Cwd)
}

func TestRelocate_Refusals(t *testing.T) {
	for name, command := range map[string]mover.Relocate{
		"a thread that works needs a directory": {ThreadID: threadID},
		"needs a thread":                        {ThreadID: "missing", Cwd: "/elsewhere"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(record.StateReady)

			_, err := w.records.Apply(t.Context(), command)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
