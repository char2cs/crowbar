package migration_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func twoProjects(
	madeA time.Time,
	madeB time.Time,
) (
	h migration.LegacyHome,
) {
	return migration.LegacyHome{
		Projects: []domain.Project{{ID: "pa"}, {ID: "pb"}},
		Workspaces: []domain.Workspace{
			{ID: "home-b", ProjectID: "pb", Kind: domain.WorkspaceKindHome, CreatedAt: madeB},
			{ID: "home-a", ProjectID: "pa", Kind: domain.WorkspaceKindHome, CreatedAt: madeA},
		},
		Folders: []tree.Folder{{ID: "loose", Name: "Loose"}},
		Nodes:   []tree.Node{{ID: "loose", Kind: tree.KindFolder}},
	}
}

func TestClassify_ALooseFolderGoesToTheOldestProject(t *testing.T) {
	tests := []struct {
		name  string
		madeA time.Time
		madeB time.Time
		want  string
	}{
		{"older home wins", epoch(), epoch().Add(time.Hour), "pa"},
		{"older home wins when listed first", epoch().Add(time.Hour), epoch(), "pb"},
		{"a tie goes to the smaller project id", epoch(), epoch(), "pa"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := migration.Classify(twoProjects(tt.madeA, tt.madeB))

			assert.Contains(t, treeOf(got, tt.want).Folders, "loose")
		})
	}
}

func TestClassify_ALooseFolderTakesTheHomeOfItsNeighbour(t *testing.T) {
	h := twoProjects(epoch(), epoch().Add(time.Hour))
	h.Chats = []migration.LegacyChat{{ID: "c1", Workspace: "home-b", Placement: tree.Placement{ParentID: "loose"}}}

	got := migration.Classify(h)

	assert.Equal(t, "home-b", treeOf(got, "pb").Folders["loose"].HomeID)
}

func TestClassify_AParentCycleTerminates(t *testing.T) {
	h := twoProjects(epoch(), epoch().Add(time.Hour))
	h.Folders = []tree.Folder{{ID: "x", Name: "X"}, {ID: "y", Name: "Y"}}
	h.Nodes = []tree.Node{
		{ID: "x", Kind: tree.KindFolder, ParentID: "y"},
		{ID: "y", Kind: tree.KindFolder, ParentID: "x"},
	}

	got := migration.Classify(h)

	assert.Len(t, treeOf(got, "pa").Folders, 2)
}

func treeOf(
	snapshot migration.LegacySnapshot,
	project string,
) (
	found tree.Tree,
) {
	for _, candidate := range snapshot.Trees {
		if candidate.ProjectID == project {
			return candidate
		}
	}
	return tree.Empty(project)
}
