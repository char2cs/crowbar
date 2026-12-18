package snapshot

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

func twoProjects(
	madeA time.Time,
	madeB time.Time,
) (
	h Home,
) {
	return Home{
		Projects: []workspace.Project{{ID: "pa"}, {ID: "pb"}},
		Workspaces: []workspace.Workspace{
			{ID: "home-b", ProjectID: "pb", Kind: workspace.KindHome, CreatedAt: madeB},
			{ID: "home-a", ProjectID: "pa", Kind: workspace.KindHome, CreatedAt: madeA},
		},
		Folders: []node.Folder{{ID: "loose", Name: "Loose"}},
		Nodes:   []node.Node{{ID: "loose", Kind: node.KindFolder}},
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
	h.Chats = []chat.Chat{{ID: "c1", Workspace: "home-b", Placement: node.Placement{ParentID: "loose"}}}

	got := Classify(h)

	assert.Equal(t, "home-b", treeOf(got, "pb").Folders["loose"].HomeID)
}

func TestClassify_AParentCycleTerminates(t *testing.T) {
	h := twoProjects(epoch(), epoch().Add(time.Hour))
	h.Folders = []node.Folder{{ID: "x", Name: "X"}, {ID: "y", Name: "Y"}}
	h.Nodes = []node.Node{
		{ID: "x", Kind: node.KindFolder, ParentID: "y"},
		{ID: "y", Kind: node.KindFolder, ParentID: "x"},
	}

	got := Classify(h)

	assert.Len(t, treeOf(got, "pa").Folders, 2)
}

func treeOf(
	snapshot Snapshot,
	project string,
) (
	found node.Tree,
) {
	for _, candidate := range snapshot.Trees {
		if candidate.ProjectID == project {
			return candidate
		}
	}
	return node.Empty(project)
}
