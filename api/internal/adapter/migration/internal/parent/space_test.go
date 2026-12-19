package parent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func parentsHome() snapshot.Home {
	return snapshot.Home{
		Projects: []workspace.Project{{ID: "p1", Name: "Alpha", Path: "/code/p1"}},
		Workspaces: []workspace.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: workspace.KindHome},
			{ID: "wcheck", ProjectID: "p1", IsDefault: true, Provisioning: workspace.Shared},
			{ID: "wtree", ProjectID: "p1", Provisioning: workspace.Provisioned},
			{ID: "wgone", ProjectID: "p1", Status: workspace.StatusDeleted},
		},
		Repos: []workspace.Repository{
			{ID: "r1", ProjectID: "p1", Name: "inside", Path: "/code/p1/inside"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
		},
		Nodes: []node.Node{
			{ID: "r1", Kind: node.KindRepo},
			{ID: "r2", Kind: node.KindRepo},
			{ID: "wcheck", Kind: node.KindWorkspace, ParentID: "r1"},
			{ID: "wtree", Kind: node.KindWorkspace, ParentID: "wcheck"},
			{ID: "wgone", Kind: node.KindWorkspace, ParentID: "r1"},
			{ID: "under-home", Kind: node.KindFolder, ParentID: "home1"},
			{ID: "under-repo", Kind: node.KindFolder, ParentID: "r1"},
			{ID: "under-checkout", Kind: node.KindFolder, ParentID: "wcheck"},
			{ID: "under-worktree", Kind: node.KindFolder, ParentID: "wtree"},
			{ID: "under-deleted", Kind: node.KindFolder, ParentID: "wgone"},
			{ID: "under-outside", Kind: node.KindFolder, ParentID: "r2"},
		},
		Folders: []node.Folder{
			{ID: "under-home", Name: "a", HomeID: "home1"},
			{ID: "under-repo", Name: "b", HomeID: "home1"},
			{ID: "under-checkout", Name: "c", HomeID: "home1"},
			{ID: "under-worktree", Name: "d", HomeID: "home1"},
			{ID: "under-deleted", Name: "e", HomeID: "home1"},
			{ID: "under-outside", Name: "f", HomeID: "home1"},
		},
	}
}

func TestSpacesImpl_PlacesFoldersByWhatTheirParentBecomes(t *testing.T) {
	written := spacefix.NewRecordedSpaces()

	require.NoError(t, spacefix.RunSpaces(t, testutil.FixtureHome(t), spacefix.SnapshotSource{Home: parentsHome()}, written))

	tests := []struct {
		name   string
		id     string
		space  string
		parent string
	}{
		{"the home workspace is the space root", "under-home", "p1", ""},
		{"a deleted workspace leaves its folder at the root", "under-deleted", "p1", ""},
		{"a repo outside the project path is the root of its own space", "under-outside", "r2", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := written.Folders[tt.id]
			assert.Equal(t, tt.space, got.Space)
			assert.Equal(t, tt.parent, got.Parent)
		})
	}
}
