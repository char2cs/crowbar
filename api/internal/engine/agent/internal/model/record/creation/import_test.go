package creation_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func importSpec(
	id string,
) creation.ImportSpec {
	return creation.ImportSpec{
		ID:                      id,
		SpaceID:                 spaceID,
		Title:                   "Old chat",
		TitleLocked:             true,
		CreatedAt:               createdAt(),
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
	h := open(t)

	got, err := h.Records.Apply(t.Context(), creation.Import{Spec: importSpec("old")})

	require.NoError(t, err)
	assert.Equal(t, record.Record{
		ID:                      "old",
		SpaceID:                 spaceID,
		Title:                   "Old chat",
		TitleLocked:             true,
		CreatedAt:               createdAt(),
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
	h := open(t)
	tests := []struct {
		name string
		spec creation.ImportSpec
	}{
		{"missing id", creation.ImportSpec{SpaceID: spaceID}},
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
	h := open(t)
	h.Create(t, "taken", spaceID)

	_, err := h.Records.Apply(t.Context(), creation.Import{Spec: importSpec("taken")})

	var coded *problem.Error
	require.ErrorAs(t, err, &coded)
	assert.Equal(t, problem.IDConflict, coded.Code)
}
