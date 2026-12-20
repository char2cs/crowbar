package creation_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRecordCreate(t *testing.T) {
	h := fixture.Open(t)

	got, err := h.Records.Apply(t.Context(), creation.Create{
		ID: "new", SpaceID: fixture.SpaceID, Cwd: "/w", Surface: "terminal", ProviderID: "codex", Now: fixture.CreatedAt(),
	})

	require.NoError(t, err)
	assert.Equal(t, record.Record{
		ID: "new", SpaceID: fixture.SpaceID, Cwd: "/w", Surface: "terminal", ProviderID: "codex", CreatedAt: fixture.CreatedAt(),
	}, got)
}

func TestRecordCreate_RejectsMissingIDs(t *testing.T) {
	h := fixture.Open(t)
	tests := []struct {
		name    string
		command creation.Create
	}{
		{"missing id", creation.Create{SpaceID: fixture.SpaceID}},
		{"missing space", creation.Create{ID: "x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.Records.Apply(t.Context(), tc.command)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}

func TestRecordCreate_RejectsAnExistingID(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, "taken", fixture.SpaceID)

	_, err := h.Records.Apply(t.Context(), creation.Create{ID: "taken", SpaceID: fixture.SpaceID})

	var coded *problem.Error
	require.ErrorAs(t, err, &coded)
	assert.Equal(t, problem.IDConflict, coded.Code)
}
