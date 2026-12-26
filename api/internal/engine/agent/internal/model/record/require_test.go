package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	modelcommand "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"

	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"
)

func TestEveryChangeNeedsAThread(t *testing.T) {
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
			err := tc.command.Validate(nil)

			require.ErrorIs(t, err, asynxModels.ErrValidation)
			require.ErrorContains(t, err, "no thread")
		})
	}
}

func TestOnlyAFailedThreadIsRefused(t *testing.T) {
	tests := []struct {
		state   string
		wantErr error
	}{
		{"", nil},
		{record.StatePending, nil},
		{record.StateReady, nil},
		{record.StateRunning, nil},
		{record.StateFailed, record.ErrFailed},
	}
	for _, tc := range tests {
		t.Run(tc.state, func(t *testing.T) {
			require.ErrorIs(t, record.RequireNotFailed(record.Record{State: tc.state}), tc.wantErr)
		})
	}
}
