package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	modelcommand "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"
)

func TestEveryChangeNeedsAThread(t *testing.T) {
	h := fixture.Open(t)
	tests := []struct {
		name    string
		command asynxModels.Command[record.Record]
	}{
		{"title", modelcommand.SetTitle{ThreadID: "ghost", Title: "x"}},
		{"selection", modelcommand.SetSelection{ThreadID: "ghost", Model: "m"}},
		{"permission level", modelcommand.SetPermissionLevel{ThreadID: "ghost", Level: "ask"}},
		{"provider", modelcommand.SetProvider{ThreadID: "ghost", ProviderID: "codex"}},
		{"surface", modelcommand.SetSurface{ThreadID: "ghost", Surface: "chat"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.Records.Apply(t.Context(), tc.command)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
			require.ErrorContains(t, err, "no thread")
		})
	}
}
