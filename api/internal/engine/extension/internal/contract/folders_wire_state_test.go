package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestFoldersWireState(t *testing.T) {
	tests := []struct {
		name   string
		state  wittypes.FolderState
		stored folder.State
		back   wittypes.FolderState
	}{
		{name: "ready", state: wittypes.FolderStateReady{}, stored: folder.Ready(), back: wittypes.FolderStateReady{}},
		{name: "busy keeps the operation, not the label", state: wittypes.FolderStateBusy{Value: "Cloning"}, stored: folder.Busy(openedOp), back: wittypes.FolderStateBusy{}},
		{name: "failed keeps the reason", state: wittypes.FolderStateFailed{Value: "boom"}, stored: folder.Failed("boom"), back: wittypes.FolderStateFailed{Value: "boom"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld().arrange(withOpenOperation())
			spec := readySpec(repoKey, "/work/a")
			spec.State = tt.state

			result, err := w.api().Upsert(w.userCtx(t), spec, nil)

			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, tt.stored, w.upserts[0].State)
			require.Equal(t, tt.back, result.Ok.Spec.State)
		})
	}
}

func TestFoldersWireStateRefusesAnUnknownState(t *testing.T) {
	w := newWorld()
	spec := readySpec(repoKey, "/work/a")
	spec.State = nil

	result, err := w.api().Upsert(w.userCtx(t), spec, nil)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorInvalid{Value: "invalid: unknown folder state"}, wiredError(t, result.Err))
}
