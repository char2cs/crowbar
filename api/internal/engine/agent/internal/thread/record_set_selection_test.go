package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestRecordSetSelection(t *testing.T) {
	h := open(t)
	h.create(t, threadID, spaceID)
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
			got, err := h.records.Apply(t.Context(), thread.RecordSetSelection{ThreadID: threadID, Model: tc.model, Effort: tc.effort})

			require.NoError(t, err)
			assert.Equal(t, tc.model, got.Model)
			assert.Equal(t, tc.effort, got.Effort)
		})
	}
}
