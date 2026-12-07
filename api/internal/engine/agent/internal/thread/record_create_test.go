package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestRecordCreate(t *testing.T) {
	h := open(t)

	got, err := h.records.Apply(t.Context(), thread.RecordCreate{
		ID: "new", SpaceID: spaceID, Cwd: "/w", Surface: "terminal", ProviderID: "codex", Now: createdAt(),
	})

	require.NoError(t, err)
	assert.Equal(t, thread.Record{
		ID: "new", SpaceID: spaceID, Cwd: "/w", Surface: "terminal", ProviderID: "codex", CreatedAt: createdAt(),
	}, got)
}

func TestRecordCreate_RejectsMissingIDs(t *testing.T) {
	h := open(t)
	tests := []struct {
		name    string
		command thread.RecordCreate
	}{
		{"missing id", thread.RecordCreate{SpaceID: spaceID}},
		{"missing space", thread.RecordCreate{ID: "x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.records.Apply(t.Context(), tc.command)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}

func TestRecordCreate_RejectsAnExistingID(t *testing.T) {
	h := open(t)
	h.create(t, "taken", spaceID)

	_, err := h.records.Apply(t.Context(), thread.RecordCreate{ID: "taken", SpaceID: spaceID})

	var coded *problem.Error
	require.ErrorAs(t, err, &coded)
	assert.Equal(t, problem.IDConflict, coded.Code)
}
