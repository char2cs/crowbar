package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func importSpec(
	id string,
) thread.ImportSpec {
	return thread.ImportSpec{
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
		Surface:                 thread.SurfaceTerminal,
	}
}

func TestRecordImport_KeepsEveryImportedFieldAndStartsReady(t *testing.T) {
	h := open(t)

	got, err := h.records.Apply(t.Context(), thread.RecordImport{Spec: importSpec("old")})

	require.NoError(t, err)
	assert.Equal(t, thread.Record{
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
		Surface:                 thread.SurfaceTerminal,
		State:                   thread.StateReady,
	}, got)
}

func TestRecordImport_RejectsMissingIDs(t *testing.T) {
	h := open(t)
	tests := []struct {
		name string
		spec thread.ImportSpec
	}{
		{"missing id", thread.ImportSpec{SpaceID: spaceID}},
		{"missing space", thread.ImportSpec{ID: "x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.records.Apply(t.Context(), thread.RecordImport{Spec: tc.spec})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}

func TestRecordImport_RejectsAnExistingID(t *testing.T) {
	h := open(t)
	h.create(t, "taken", spaceID)

	_, err := h.records.Apply(t.Context(), thread.RecordImport{Spec: importSpec("taken")})

	var coded *problem.Error
	require.ErrorAs(t, err, &coded)
	assert.Equal(t, problem.IDConflict, coded.Code)
}
