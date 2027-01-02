package ordering_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/ordering"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	spaceID  = "s1"
	gitOwner = extension.ID("git")
)

type treeStore struct {
	tree tree.Tree
}

func (s *treeStore) Reorder(
	_ context.Context,
	_ string,
	id string,
	index int,
	working threadview.Working,
) (
	tree.Tree,
	error,
) {
	return s.tree.ReorderFolder(id, index, working)
}

type workingSet map[thread.ID]bool

func (w workingSet) IsWorking(
	id thread.ID,
) bool {
	return w[id]
}

func worktree(
	id string,
	own thread.ID,
) folder.Folder {
	return folder.Restore(folder.Folder{ID: id, Space: spaceID, Parent: "repo"}, folder.ExtensionOwner(gitOwner), own)
}

func stored() *treeStore {
	repo := folder.Restore(folder.Folder{ID: "repo", Space: spaceID}, folder.ExtensionOwner(gitOwner), "")
	return &treeStore{tree: tree.Load(spaceID, []folder.Folder{repo, worktree("wt", "git")}, map[thread.ID]folder.Placement{
		"talk": {Folder: "repo"},
		"git":  {Folder: "wt", ParentThread: "talk"},
		"note": {Folder: "repo", ParentThread: "talk", Order: 1},
	})}
}

func TestRegression_AReorderedGitThreadStaysBelowItsThread(t *testing.T) {
	orderer := ordering.New(stored(), workingSet{})

	layout, err := orderer.ReorderFolder(context.Background(), request.ReorderFolder{Space: spaceID, ID: "wt", Index: 1})

	require.NoError(t, err)
	assert.Equal(t, thread.ID("talk"), layout.ParentThread("wt"))
	assert.Equal(t, 1, layout.Position("wt"))
}

func TestReorderFolder_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		working workingSet
		want    problem.Code
	}{
		{"an unknown folder", "nowhere", workingSet{}, problem.NotFound},
		{"a working thread", "wt", workingSet{"git": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ordering.New(stored(), tc.working).ReorderFolder(context.Background(), request.ReorderFolder{Space: spaceID, ID: tc.id})

			assert.Equal(t, tc.want, problem.CodeOf(err))
		})
	}
}
