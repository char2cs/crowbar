package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecordSetProvider(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, fixture.ThreadID, fixture.SpaceID)

	got, err := h.Records.Apply(t.Context(), command.SetProvider{ThreadID: fixture.ThreadID, ProviderID: "codex"})

	require.NoError(t, err)
	assert.Equal(t, "codex", got.ProviderID)
}

func TestRecordSetProvider_Rejects(t *testing.T) {
	h := fixture.Open(t)
	h.Create(t, fixture.ThreadID, fixture.SpaceID)
	tests := []struct {
		name       string
		providerID string
	}{
		{"unchanged", "claude"},
		{"empty", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.Records.Apply(t.Context(), command.SetProvider{ThreadID: fixture.ThreadID, ProviderID: tc.providerID})

			require.ErrorIs(t, err, asynxModels.ErrValidation)
		})
	}
}
