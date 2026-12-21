package ownership_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constrainthost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
)

var _ constrainthost.ConstraintsCover = (*ownership.FolderCover)(nil)

type listedFolders struct {
	folders []folder.Folder
	err     error
}

func (l listedFolders) List(
	_ context.Context,
	_ extension.ID,
	_ string,
) (
	[]folder.Folder,
	error,
) {
	return l.folders, l.err
}

func TestFolderCover(t *testing.T) {
	tests := []struct {
		name    string
		folders []folder.Folder
		path    string
		want    bool
	}{
		{name: "the folder path itself", folders: []folder.Folder{{Path: "/work/wt"}}, path: "/work/wt", want: true},
		{name: "a path inside the folder", folders: []folder.Folder{{Path: "/work/wt"}}, path: "/work/wt/src/a.go", want: true},
		{name: "a sibling is not covered", folders: []folder.Folder{{Path: "/work/wt"}}, path: "/work/wt2/a.go", want: false},
		{name: "a parent is not covered", folders: []folder.Folder{{Path: "/work/wt"}}, path: "/work", want: false},
		{name: "a folder without a path covers nothing", folders: []folder.Folder{{}}, path: "/work", want: false},
		{name: "any one folder is enough", folders: []folder.Folder{{Path: "/a"}, {Path: "/b"}}, path: "/b/x", want: true},
		{name: "no folders", path: "/b/x", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cover := ownership.NewFolderCover(listedFolders{folders: tt.folders})

			got, err := cover.Covers(context.Background(), "git", "space-1", tt.path)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFolderCoverSurfacesAListFailure(t *testing.T) {
	boom := errors.New("store down")
	cover := ownership.NewFolderCover(listedFolders{err: boom})

	covered, err := cover.Covers(context.Background(), "git", "space-1", "/a")

	require.ErrorIs(t, err, boom)
	require.False(t, covered)
}
