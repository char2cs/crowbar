package classifier

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

func twoProjects(
	madeA time.Time,
	madeB time.Time,
) (
	h snapshot.Home,
) {
	return snapshot.Home{
		Projects: []legacy.Project{{ID: "pa"}, {ID: "pb"}},
		Workspaces: []legacy.Workspace{
			{ID: "home-b", ProjectID: "pb", Kind: legacy.KindHome, CreatedAt: madeB},
			{ID: "home-a", ProjectID: "pa", Kind: legacy.KindHome, CreatedAt: madeA},
		},
		Folders: []tree.Folder{{ID: "loose", Name: "Loose"}},
		Nodes:   []tree.Node{{ID: "loose", Kind: tree.KindFolder}},
	}
}

func TestClassify_AParentCycleTerminates(t *testing.T) {
	h := twoProjects(epoch(), epoch().Add(time.Hour))
	h.Folders = []tree.Folder{{ID: "x", Name: "X", HomeID: "home-a"}, {ID: "y", Name: "Y", HomeID: "home-a"}}
	h.Nodes = []tree.Node{
		{ID: "x", Kind: tree.KindFolder, ParentID: "y"},
		{ID: "y", Kind: tree.KindFolder, ParentID: "x"},
	}

	got := Classify(h)

	assert.Len(t, treeOf(got, "pa").Folders, 2)
}

func treeOf(
	snap snapshot.Snapshot,
	project string,
) (
	found tree.Tree,
) {
	for _, candidate := range snap.Trees {
		if candidate.ProjectID == project {
			return candidate
		}
	}
	return tree.Empty(project)
}
