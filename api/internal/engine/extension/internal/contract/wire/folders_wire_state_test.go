package wire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const openedOp = "op-1"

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
			spec := readySpec(repoKey, "/work/a")
			spec.State = tt.state

			modeled, err := wire.ModelSpec(spec, openedOp)

			require.NoError(t, err)
			require.Equal(t, tt.stored, modeled.State)
			require.Equal(t, tt.back, wire.WireFolder(folder.Folder{State: modeled.State}, nil).Spec.State)
		})
	}
}

func TestFoldersWireStateRefusesAnUnknownState(t *testing.T) {
	spec := readySpec(repoKey, "/work/a")
	spec.State = nil

	_, err := wire.ModelSpec(spec, openedOp)

	require.EqualError(t, err, "invalid: unknown folder state")
}

func readySpec(
	key string,
	path string,
) wittypes.FolderSpec {
	return wittypes.FolderSpec{
		SpaceId: spaceID, Key: key, Path: &path,
		Style: wittypes.Style{Font: wittypes.FontText, TitleFrom: wittypes.TitleFromLabel, Label: key},
		State: wittypes.FolderStateReady{},
	}
}
