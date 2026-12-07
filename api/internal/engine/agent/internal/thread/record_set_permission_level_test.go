package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestRecordSetPermissionLevel(t *testing.T) {
	h := open(t)
	h.create(t, threadID, spaceID)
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
			got, err := h.records.Apply(t.Context(), thread.RecordSetPermissionLevel{ThreadID: threadID, Level: tc.level, Explicit: tc.explicit})

			require.NoError(t, err)
			assert.Equal(t, tc.level, got.PermissionLevel)
			assert.Equal(t, tc.explicit, got.PermissionLevelExplicit)
		})
	}
}

func TestRecordSetPermissionLevel_RejectsAMissingLevel(t *testing.T) {
	h := open(t)
	h.create(t, threadID, spaceID)

	_, err := h.records.Apply(t.Context(), thread.RecordSetPermissionLevel{ThreadID: threadID})

	require.ErrorIs(t, err, asynxModels.ErrValidation)
}
