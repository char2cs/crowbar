package classifier

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

func TestClassify_TreesReproduceTheLegacyPlacementResult(t *testing.T) {
	h := baseHome()
	h.Projects = append(h.Projects, legacy.Project{ID: "p2"})
	h.Workspaces = append(h.Workspaces,
		legacy.Workspace{ID: "home2", ProjectID: "p2", Kind: legacy.KindHome, CreatedAt: epoch().Add(time.Hour)})
	h.Folders = []tree.Folder{
		{ID: "f-home", Name: "A", HomeID: "home2"},
		{ID: "f-loose", Name: "B"},
		{ID: "f-dead", Name: "C", RepositoryID: "r-gone"},
	}
	h.Chats = []tree.Chat{
		{ID: "c1", Workspace: "home1", Placement: tree.Placement{ParentID: "gone", Order: 1}},
		{ID: "c2", Workspace: "home2"},
	}
	h.Nodes = append(h.Nodes,
		tree.Node{ID: "f-home", Kind: tree.KindFolder},
		tree.Node{ID: "f-loose", Kind: tree.KindFolder},
		tree.Node{ID: "f-dead", Kind: tree.KindFolder},
		tree.Node{ID: "ws-gone", Kind: tree.KindWorkspace, ParentID: "f-dead"},
	)

	got := Classify(h)

	byProject := map[string]tree.Tree{}
	for _, tr := range got.Trees {
		byProject[tr.ProjectID] = tr
	}
	assert.Equal(t, tree.Placement{Order: 1}, byProject["p1"].Chats["c1"], "a dangling parent hangs at the root")
	assert.Contains(t, byProject["p2"].Folders, "f-home")
	assert.Equal(t, "home1", byProject["p1"].Folders["f-loose"].HomeID, "a loose folder goes to the oldest project's home")
	assert.NotContains(t, byProject[tree.Unplaced].Folders, "f-dead")
	assert.Equal(t, 1, got.Tally["p1"][snapshot.FateRehungToRoot])
	assert.Equal(t, 3, got.Tally[tree.Unplaced][snapshot.FateDroppedOrphan], "a dead folder counts under its node and its table row, a dead workspace once")
}
