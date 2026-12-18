package wire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestFoldersWireState(t *testing.T) {
	tests := []struct {
		name   string
		state  runtime.FolderState
		stored folder.State
		back   runtime.FolderState
	}{
		{name: "ready", state: runtime.FolderStateReady{}, stored: folder.Ready(), back: runtime.FolderStateReady{}},
		{name: "busy keeps the operation, not the label", state: runtime.FolderStateBusy{Value: "Cloning"}, stored: folder.Busy(foldertest.OpenedOp), back: runtime.FolderStateBusy{}},
		{name: "failed keeps the reason", state: runtime.FolderStateFailed{Value: "boom"}, stored: folder.Failed("boom"), back: runtime.FolderStateFailed{Value: "boom"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := foldertest.NewWorld().Arrange(foldertest.WithOpenOperation())
			spec := foldertest.ReadySpec(foldertest.RepoKey, "/work/a")
			spec.State = tt.state

			result, err := w.Api().Upsert(w.UserCtx(t), spec, nil)

			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, tt.stored, w.Upserts[0].State)
			require.Equal(t, tt.back, result.Ok.Spec.State)
		})
	}
}

func TestFoldersWireStateRefusesAnUnknownState(t *testing.T) {
	w := foldertest.NewWorld()
	spec := foldertest.ReadySpec(foldertest.RepoKey, "/work/a")
	spec.State = nil

	result, err := w.Api().Upsert(w.UserCtx(t), spec, nil)

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorInvalid{Value: "invalid: unknown folder state"}, foldertest.WiredError(t, result.Err))
}
