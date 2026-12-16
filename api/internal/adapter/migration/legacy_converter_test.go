package migration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestClassify_TreesReproduceTheLegacyPlacementResult(t *testing.T) {
	h := baseHome()
	h.Projects = append(h.Projects, legacyProject{ID: "p2"})
	h.Workspaces = append(h.Workspaces,
		legacyWorkspace{ID: "home2", ProjectID: "p2", Kind: legacyKindHome, CreatedAt: epoch().Add(time.Hour)})
	h.Folders = []legacyTreeFolder{
		{ID: "f-home", Name: "A", HomeID: "home2"},
		{ID: "f-loose", Name: "B"},
		{ID: "f-dead", Name: "C", RepositoryID: "r-gone"},
	}
	h.Chats = []LegacyChat{
		{ID: "c1", Workspace: "home1", Placement: legacyPlacement{ParentID: "gone", Order: 1}},
		{ID: "c2", Workspace: "home2"},
	}
	h.Nodes = append(h.Nodes,
		legacyNode{ID: "f-home", Kind: legacyNodeKindFolder},
		legacyNode{ID: "f-loose", Kind: legacyNodeKindFolder},
		legacyNode{ID: "f-dead", Kind: legacyNodeKindFolder},
		legacyNode{ID: "ws-gone", Kind: legacyNodeKindWorkspace, ParentID: "f-dead"},
	)

	got := Classify(h)

	byProject := map[string]legacyTree{}
	for _, tr := range got.Trees {
		byProject[tr.ProjectID] = tr
	}
	assert.Equal(t, legacyPlacement{Order: 1}, byProject["p1"].Chats["c1"], "a dangling parent hangs at the root")
	assert.Contains(t, byProject["p2"].Folders, "f-home")
	assert.Equal(t, "home1", byProject["p1"].Folders["f-loose"].HomeID, "a loose folder goes to the oldest project's home")
	assert.NotContains(t, byProject[legacyUnplaced].Folders, "f-dead")
	assert.Equal(t, 1, got.Tally["p1"][FateRehungToRoot])
	assert.Equal(t, 3, got.Tally[legacyUnplaced][FateDroppedOrphan], "a dead folder counts under its node and its table row, a dead workspace once")
}
