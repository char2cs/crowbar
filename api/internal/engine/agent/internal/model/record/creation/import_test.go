package creation_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func importSpec(
	id string,
) creation.ImportSpec {
	return creation.ImportSpec{
		ID:                      id,
		SpaceID:                 fixture.SpaceID,
		Title:                   "Old chat",
		TitleLocked:             true,
		CreatedAt:               fixture.CreatedAt(),
		Cwd:                     "/w",
		ProviderID:              "codex",
		Model:                   "gpt",
		Effort:                  "high",
		PermissionLevel:         "plan",
		PermissionLevelExplicit: true,
		Surface:                 model.SurfaceTerminal,
	}
}

func TestRecordImport_KeepsEveryImportedFieldAndStartsReady(t *testing.T) {
	h := fixture.Open(t)

	got, err := h.Records.Apply(t.Context(), creation.Import{Spec: importSpec("old")})

	require.NoError(t, err)
	assert.Equal(t, record.Record{
		ID:                      "old",
		SpaceID:                 fixture.SpaceID,
		Title:                   "Old chat",
		TitleLocked:             true,
		CreatedAt:               fixture.CreatedAt(),
		Cwd:                     "/w",
		ProviderID:              "codex",
		Model:                   "gpt",
		Effort:                  "high",
		PermissionLevel:         "plan",
		PermissionLevelExplicit: true,
		Surface:                 model.SurfaceTerminal,
		State:                   record.StateReady,
	}, got)
}

func TestRecordImport_RejectsMissingIDs(t *testing.T) {
	h := fixture.Open(t)
	tests := []struct {
		name string
		spec creation.ImportSpec
	}{
		{"missing id", creation.ImportSpec{SpaceID: fixture.SpaceID}},
		{"missing space", creation.ImportSpec{ID: "x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.Records.Apply(t.Context(), creation.Import{Spec: tc.spec})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}

func TestRecordImport_RejectsAnExistingID(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, "taken", fixture.SpaceID)

	_, err := h.Records.Apply(t.Context(), creation.Import{Spec: importSpec("taken")})

	var coded *problem.Error
	require.ErrorAs(t, err, &coded)
	assert.Equal(t, problem.IDConflict, coded.Code)
}
