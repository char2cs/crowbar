package migration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func twoProjects(
	madeA time.Time,
	madeB time.Time,
) (
	h LegacyHome,
) {
	return LegacyHome{
		Projects: []legacyProject{{ID: "pa"}, {ID: "pb"}},
		Workspaces: []legacyWorkspace{
			{ID: "home-b", ProjectID: "pb", Kind: legacyKindHome, CreatedAt: madeB},
			{ID: "home-a", ProjectID: "pa", Kind: legacyKindHome, CreatedAt: madeA},
		},
		Folders: []legacyTreeFolder{{ID: "loose", Name: "Loose"}},
		Nodes:   []legacyNode{{ID: "loose", Kind: legacyNodeKindFolder}},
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
			got := Classify(twoProjects(tt.madeA, tt.madeB))

			assert.Contains(t, treeOf(got, tt.want).Folders, "loose")
		})
	}
}

func TestClassify_ALooseFolderTakesTheHomeOfItsNeighbour(t *testing.T) {
	h := twoProjects(epoch(), epoch().Add(time.Hour))
	h.Chats = []LegacyChat{{ID: "c1", Workspace: "home-b", Placement: legacyPlacement{ParentID: "loose"}}}

	got := Classify(h)

	assert.Equal(t, "home-b", treeOf(got, "pb").Folders["loose"].HomeID)
}

func TestClassify_AParentCycleTerminates(t *testing.T) {
	h := twoProjects(epoch(), epoch().Add(time.Hour))
	h.Folders = []legacyTreeFolder{{ID: "x", Name: "X"}, {ID: "y", Name: "Y"}}
	h.Nodes = []legacyNode{
		{ID: "x", Kind: legacyNodeKindFolder, ParentID: "y"},
		{ID: "y", Kind: legacyNodeKindFolder, ParentID: "x"},
	}

	got := Classify(h)

	assert.Len(t, treeOf(got, "pa").Folders, 2)
}

func treeOf(
	snapshot LegacySnapshot,
	project string,
) (
	found legacyTree,
) {
	for _, candidate := range snapshot.Trees {
		if candidate.ProjectID == project {
			return candidate
		}
	}
	return emptyLegacyTree(project)
}
