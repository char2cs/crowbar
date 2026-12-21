package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecordSetPermissionLevel(t *testing.T) {
	h := open(t)
	h.Create(t, threadID, spaceID)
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
			got, err := h.Records.Apply(t.Context(), command.SetPermissionLevel{ThreadID: threadID, Level: tc.level, Explicit: tc.explicit})

			require.NoError(t, err)
			assert.Equal(t, tc.level, got.PermissionLevel)
			assert.Equal(t, tc.explicit, got.PermissionLevelExplicit)
		})
	}
}

func TestRecordSetPermissionLevel_RejectsAMissingLevel(t *testing.T) {
	h := open(t)
	h.Create(t, threadID, spaceID)

	_, err := h.Records.Apply(t.Context(), command.SetPermissionLevel{ThreadID: threadID})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
