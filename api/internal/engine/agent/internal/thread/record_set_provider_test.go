package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestRecordSetProvider(t *testing.T) {
	h := open(t)
	h.create(t, threadID, spaceID)

	got, err := h.records.Apply(t.Context(), thread.RecordSetProvider{ThreadID: threadID, ProviderID: "codex"})

	require.NoError(t, err)
	assert.Equal(t, "codex", got.ProviderID)
}

func TestRecordSetProvider_Rejects(t *testing.T) {
	h := open(t)
	h.create(t, threadID, spaceID)
	tests := []struct {
		name       string
		providerID string
	}{
		{"unchanged", "claude"},
		{"empty", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.records.Apply(t.Context(), thread.RecordSetProvider{ThreadID: threadID, ProviderID: tc.providerID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
