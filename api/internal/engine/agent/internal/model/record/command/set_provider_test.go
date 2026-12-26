package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

func TestRecordSetProvider(t *testing.T) {
	h := open(t)
	h.Create(t, threadID, spaceID)

	got, err := h.Records.Apply(t.Context(), command.SetProvider{ThreadID: threadID, ProviderID: "codex"})

	require.NoError(t, err)
	assert.Equal(t, "codex", got.ProviderID)
}

func TestRecordSetProvider_Rejects(t *testing.T) {
	h := open(t)
	h.Create(t, threadID, spaceID)
	tests := []struct {
		name       string
		providerID string
	}{
		{"unchanged", "claude"},
		{"empty", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.Records.Apply(t.Context(), command.SetProvider{ThreadID: threadID, ProviderID: tc.providerID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
