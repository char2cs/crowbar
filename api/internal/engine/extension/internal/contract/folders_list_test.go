package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestFoldersList(t *testing.T) {
	child := storedFolder(worktreeKey, "/work/a/wt", folder.Failed("boom"), threadOne)
	child.Parent = "id-" + repoKey
	child.Style = style.Style{Icon: "star", Font: style.FontMono, TitleFrom: style.TitleFromThread, Label: "wt", Subtext: "sub", View: "view"}
	w := newWorld()
	w.folders = []folder.Folder{storedFolder(repoKey, "/work/a", folder.Ready(), ""), child}

	result, err := w.api().List(w.userCtx(t), spaceID)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Len(t, result.Ok, 2)
	require.Equal(t, runtime.Folder{
		Spec: runtime.FolderSpec{
			SpaceId:   spaceID,
			Key:       worktreeKey,
			Parent:    ptr(repoKey),
			Path:      ptr("/work/a/wt"),
			Style:     runtime.Style{Icon: "star", Font: runtime.FontMono, Label: "wt", Subtext: ptr("sub"), TitleFrom: runtime.TitleFromThread, View: ptr("view")},
			State:     runtime.FolderStateFailed{Value: "boom"},
			ForThread: ptr(string(threadOne)),
		},
		Id:  "id-" + worktreeKey,
		Rev: 3,
	}, result.Ok[1])
	require.Nil(t, result.Ok[0].Spec.Parent)
	require.Equal(t, runtime.FolderStateReady{}, result.Ok[0].Spec.State)
}

func TestFoldersListFailure(t *testing.T) {
	tests := []struct {
		name string
		want runtime.Error
		err  error
	}{
		{name: "store failure", err: assertErr("disk"), want: runtime.ErrorFailed{Value: "contract: folders list space-1: disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.listErr = tt.err

			result, err := w.api().List(w.ctx(t, origin.User(), nil), spaceID)

			require.NoError(t, err)
			require.Equal(t, tt.want, wiredError(t, result.Err))
		})
	}
}
