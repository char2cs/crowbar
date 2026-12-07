package migration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func parentsHome() migration.LegacyHome {
	return migration.LegacyHome{
		Projects: []domain.Project{{ID: "p1", Name: "Alpha", Path: "/code/p1"}},
		Workspaces: []domain.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: domain.WorkspaceKindHome},
			{ID: "wcheck", ProjectID: "p1", IsDefault: true, Provisioning: domain.WorkspaceShared},
			{ID: "wtree", ProjectID: "p1", Provisioning: domain.WorkspaceProvisioned},
			{ID: "wgone", ProjectID: "p1", Status: domain.WorkspaceStatusDeleted},
		},
		Repos: []domain.Repository{
			{ID: "r1", ProjectID: "p1", Name: "inside", Path: "/code/p1/inside"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
		},
		Nodes: []tree.Node{
			{ID: "r1", Kind: tree.KindRepo},
			{ID: "r2", Kind: tree.KindRepo},
			{ID: "wcheck", Kind: tree.KindWorkspace, ParentID: "r1"},
			{ID: "wtree", Kind: tree.KindWorkspace, ParentID: "wcheck"},
			{ID: "wgone", Kind: tree.KindWorkspace, ParentID: "r1"},
			{ID: "under-home", Kind: tree.KindFolder, ParentID: "home1"},
			{ID: "under-repo", Kind: tree.KindFolder, ParentID: "r1"},
			{ID: "under-checkout", Kind: tree.KindFolder, ParentID: "wcheck"},
			{ID: "under-worktree", Kind: tree.KindFolder, ParentID: "wtree"},
			{ID: "under-deleted", Kind: tree.KindFolder, ParentID: "wgone"},
			{ID: "under-outside", Kind: tree.KindFolder, ParentID: "r2"},
		},
		Folders: []tree.Folder{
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
	written := newRecordedSpaces()

	require.NoError(t, runSpaces(t, testutil.FixtureHome(t), snapshotSource{home: parentsHome()}, written))

	tests := []struct {
		name   string
		id     string
		space  string
		parent string
	}{
		{"the home workspace is the space root", "under-home", "p1", ""},
		{"a repo stays the parent as a folder of the same id", "under-repo", "p1", "r1"},
		{"the default checkout is merged into its repo", "under-checkout", "p1", "r1"},
		{"a worktree stays the parent as a folder of the same id", "under-worktree", "p1", "wtree"},
		{"a deleted workspace leaves its folder at the root", "under-deleted", "p1", ""},
		{"a repo outside the project path is the root of its own space", "under-outside", "r2", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := written.folders[tt.id]
			assert.Equal(t, tt.space, got.Space)
			assert.Equal(t, tt.parent, got.Parent)
		})
	}
}
