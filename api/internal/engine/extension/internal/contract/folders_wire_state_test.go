package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestFoldersWireState(t *testing.T) {
	tests := []struct {
		name   string
		state  wit.FolderState
		stored folder.State
		back   wit.FolderState
	}{
		{name: "ready", state: wit.FolderStateReady{}, stored: folder.Ready(), back: wit.FolderStateReady{}},
		{name: "busy keeps the operation, not the label", state: wit.FolderStateBusy{Value: "Cloning"}, stored: folder.Busy(openedOp), back: wit.FolderStateBusy{}},
		{name: "failed keeps the reason", state: wit.FolderStateFailed{Value: "boom"}, stored: folder.Failed("boom"), back: wit.FolderStateFailed{Value: "boom"}},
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
	require.Equal(t, wit.ErrorInvalid{Value: "invalid: unknown folder state"}, wiredError(t, result.Err))
}
