package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func parentsHome() LegacyHome {
	return LegacyHome{
		Projects: []legacyProject{{ID: "p1", Name: "Alpha", Path: "/code/p1"}},
		Workspaces: []legacyWorkspace{
			{ID: "home1", ProjectID: "p1", Kind: legacyKindHome},
			{ID: "wcheck", ProjectID: "p1", IsDefault: true, Provisioning: legacyShared},
			{ID: "wtree", ProjectID: "p1", Provisioning: legacyProvisioned},
			{ID: "wgone", ProjectID: "p1", Status: legacyStatusDeleted},
		},
		Repos: []legacyRepository{
			{ID: "r1", ProjectID: "p1", Name: "inside", Path: "/code/p1/inside"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
		},
		Nodes: []legacyNode{
			{ID: "r1", Kind: legacyNodeKindRepo},
			{ID: "r2", Kind: legacyNodeKindRepo},
			{ID: "wcheck", Kind: legacyNodeKindWorkspace, ParentID: "r1"},
			{ID: "wtree", Kind: legacyNodeKindWorkspace, ParentID: "wcheck"},
			{ID: "wgone", Kind: legacyNodeKindWorkspace, ParentID: "r1"},
			{ID: "under-home", Kind: legacyNodeKindFolder, ParentID: "home1"},
			{ID: "under-repo", Kind: legacyNodeKindFolder, ParentID: "r1"},
			{ID: "under-checkout", Kind: legacyNodeKindFolder, ParentID: "wcheck"},
			{ID: "under-worktree", Kind: legacyNodeKindFolder, ParentID: "wtree"},
			{ID: "under-deleted", Kind: legacyNodeKindFolder, ParentID: "wgone"},
			{ID: "under-outside", Kind: legacyNodeKindFolder, ParentID: "r2"},
		},
		Folders: []legacyTreeFolder{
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
