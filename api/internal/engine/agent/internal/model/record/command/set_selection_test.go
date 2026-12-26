package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecordSetSelection(t *testing.T) {
	h := open(t)
	h.Create(t, threadID, spaceID)
	tests := []struct {
		name   string
		model  string
		effort string
	}{
		{"sets both", "opus", "high"},
		{"clears effort", "opus", ""},
		{"clears both", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := h.Records.Apply(t.Context(), command.SetSelection{ThreadID: threadID, Model: tc.model, Effort: tc.effort})

			require.NoError(t, err)
			assert.Equal(t, tc.model, got.Model)
			assert.Equal(t, tc.effort, got.Effort)
		})
	}
}
