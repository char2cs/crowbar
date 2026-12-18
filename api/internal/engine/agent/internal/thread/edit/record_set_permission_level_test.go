package edit_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
)

func TestRecordSetPermissionLevel(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, fixture.ThreadID, fixture.SpaceID)
	tests := []struct {
		name     string
		level    string
		explicit bool
	}{
		{"seeded", "ask", false},
		{"explicit", "auto", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := h.Records.Apply(t.Context(), edit.SetPermissionLevel{ThreadID: fixture.ThreadID, Level: tc.level, Explicit: tc.explicit})

			require.NoError(t, err)
			assert.Equal(t, tc.level, got.PermissionLevel)
			assert.Equal(t, tc.explicit, got.PermissionLevelExplicit)
		})
	}
}

func TestRecordSetPermissionLevel_RejectsAMissingLevel(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, fixture.ThreadID, fixture.SpaceID)

	_, err := h.Records.Apply(t.Context(), edit.SetPermissionLevel{ThreadID: fixture.ThreadID})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
