package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func TestEveryChangeNeedsAThread(t *testing.T) {
	h := fixture.Open(t)
	tests := []struct {
		name    string
		command asynxModels.Command[record.Record]
	}{
		{"title", edit.SetTitle{ThreadID: "ghost", Title: "x"}},
		{"selection", edit.SetSelection{ThreadID: "ghost", Model: "m"}},
		{"permission level", edit.SetPermissionLevel{ThreadID: "ghost", Level: "ask"}},
		{"provider", edit.SetProvider{ThreadID: "ghost", ProviderID: "codex"}},
		{"surface", edit.SetSurface{ThreadID: "ghost", Surface: "chat"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.Records.Apply(t.Context(), tc.command)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
			require.ErrorContains(t, err, "no thread")
		})
	}
}
