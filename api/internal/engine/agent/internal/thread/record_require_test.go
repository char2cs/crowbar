package thread_test

import (
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestEveryChangeNeedsAThread(t *testing.T) {
	h := open(t)
	tests := []struct {
		name    string
		command asynxModels.Command[thread.Record]
	}{
		{"title", thread.RecordSetTitle{ThreadID: "ghost", Title: "x"}},
		{"selection", thread.RecordSetSelection{ThreadID: "ghost", Model: "m"}},
		{"permission level", thread.RecordSetPermissionLevel{ThreadID: "ghost", Level: "ask"}},
		{"provider", thread.RecordSetProvider{ThreadID: "ghost", ProviderID: "codex"}},
		{"surface", thread.RecordSetSurface{ThreadID: "ghost", Surface: "chat"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.records.Apply(t.Context(), tc.command)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
			require.ErrorContains(t, err, "no thread")
		})
	}
}
