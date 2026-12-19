package snapshot

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

func TestClassify_TreesReproduceTheLegacyPlacementResult(t *testing.T) {
	h := baseHome()
	h.Projects = append(h.Projects, workspace.Project{ID: "p2"})
	h.Workspaces = append(h.Workspaces,
		workspace.Workspace{ID: "home2", ProjectID: "p2", Kind: workspace.KindHome, CreatedAt: epoch().Add(time.Hour)})
	h.Folders = []node.Folder{
		{ID: "f-home", Name: "A", HomeID: "home2"},
		{ID: "f-loose", Name: "B"},
		{ID: "f-dead", Name: "C", RepositoryID: "r-gone"},
	}
	h.Chats = []chat.Chat{
		{ID: "c1", Workspace: "home1", Placement: node.Placement{ParentID: "gone", Order: 1}},
		{ID: "c2", Workspace: "home2"},
	}
	h.Nodes = append(h.Nodes,
		node.Node{ID: "f-home", Kind: node.KindFolder},
		node.Node{ID: "f-loose", Kind: node.KindFolder},
		node.Node{ID: "f-dead", Kind: node.KindFolder},
		node.Node{ID: "ws-gone", Kind: node.KindWorkspace, ParentID: "f-dead"},
	)

	got := Classify(h)

	byProject := map[string]node.Tree{}
	for _, tr := range got.Trees {
		byProject[tr.ProjectID] = tr
	}
	assert.Equal(t, node.Placement{Order: 1}, byProject["p1"].Chats["c1"], "a dangling parent hangs at the root")
	assert.Contains(t, byProject["p2"].Folders, "f-home")
	assert.Equal(t, "home1", byProject["p1"].Folders["f-loose"].HomeID, "a loose folder goes to the oldest project's home")
	assert.NotContains(t, byProject[node.Unplaced].Folders, "f-dead")
	assert.Equal(t, 1, got.Tally["p1"][row.FateRehungToRoot])
	assert.Equal(t, 3, got.Tally[node.Unplaced][row.FateDroppedOrphan], "a dead folder counts under its node and its table row, a dead workspace once")
}
