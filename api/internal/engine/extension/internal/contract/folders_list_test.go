package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestFoldersList(t *testing.T) {
	child := storedFolder(worktreeKey, "/work/a/wt", folder.Failed("boom"), threadOne)
	child.Parent = "id-" + repoKey
	child.Style = folder.Style{Icon: "star", Font: folder.FontMono, TitleFrom: folder.TitleFromThread, Label: "wt", Subtext: "sub", View: "view"}
	w := newWorld()
	w.folders = []folder.Folder{storedFolder(repoKey, "/work/a", folder.Ready(), ""), child}

	result, err := w.api().List(w.userCtx(t), spaceID)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Len(t, result.Ok, 2)
	require.Equal(t, wit.Folder{
		Spec: wit.FolderSpec{
			SpaceId:   spaceID,
			Key:       worktreeKey,
			Parent:    ptr(repoKey),
			Path:      ptr("/work/a/wt"),
			Style:     wit.Style{Icon: "star", Font: wit.FontMono, Label: "wt", Subtext: ptr("sub"), TitleFrom: wit.TitleFromThread, View: ptr("view")},
			State:     wit.FolderStateFailed{Value: "boom"},
			ForThread: ptr(string(threadOne)),
		},
		Id:  "id-" + worktreeKey,
		Rev: 3,
	}, result.Ok[1])
	require.Nil(t, result.Ok[0].Spec.Parent)
	require.Equal(t, wit.FolderStateReady{}, result.Ok[0].Spec.State)
}

func TestFoldersListFailure(t *testing.T) {
	tests := []struct {
		name string
		want wit.Error
		err  error
	}{
		{name: "store failure", err: assertErr("disk"), want: wit.ErrorFailed{Value: "contract: folders list space-1: disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.listErr = tt.err

			result, err := w.api().List(w.ctx(t, domain.UserOrigin(), nil), spaceID)

			require.NoError(t, err)
			require.Equal(t, tt.want, wiredError(t, result.Err))
		})
	}
}
