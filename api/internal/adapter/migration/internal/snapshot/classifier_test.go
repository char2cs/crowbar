package snapshot

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	rowpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

func epoch() time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}

func classOf(
	snapshot Snapshot,
	id string,
) (
	class rowpkg.Class,
) {
	for _, row := range snapshot.Rows {
		if row.ID == id {
			return row.Class
		}
	}
	return ""
}

func fateOf(
	snapshot Snapshot,
	id string,
) (
	fate rowpkg.Fate,
) {
	for _, row := range snapshot.Rows {
		if row.ID == id {
			return row.Fate
		}
	}
	return ""
}

func baseHome() Home {
	return Home{
		Projects: []workspace.Project{{ID: "p1", Path: "/code/p1"}},
		Workspaces: []workspace.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: workspace.KindHome, CreatedAt: epoch()},
		},
		Repos: []workspace.Repository{{ID: "r1", ProjectID: "p1", Path: "/code/p1/r1"}},
		Nodes: []node.Node{{ID: "r1", Kind: node.KindRepo}},
	}
}

func TestClassify_WorkspaceShapes(t *testing.T) {
	tests := []struct {
		name      string
		workspace workspace.Workspace
		parent    string
		want      rowpkg.Class
	}{
		{"provisioned_workspace", workspace.Workspace{Provisioning: workspace.Provisioned}, "r1", rowpkg.ClassProvisioned},
		{"default checkout", workspace.Workspace{IsDefault: true, Provisioning: workspace.Shared}, "r1", rowpkg.ClassDefaultCheckout},
		{"held placeholder", workspace.Workspace{Provisioning: workspace.Placeholder, HeldByPath: "/other"}, "r1", rowpkg.ClassHeldPlaceholder},
		{"unheld placeholder", workspace.Workspace{Provisioning: workspace.Placeholder}, "r1", rowpkg.ClassUnheldPlaceholder},
		{"deleted tombstone", workspace.Workspace{Status: workspace.StatusDeleted}, "r1", rowpkg.ClassDeletedWorkspace},
		{"under a chat", workspace.Workspace{Provisioning: workspace.Provisioned}, "c1", rowpkg.ClassWorkspaceUnderChat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := baseHome()
			tt.workspace.ID, tt.workspace.ProjectID, tt.workspace.RepositoryID = "w1", "p1", "r1"
			h.Workspaces = append(h.Workspaces, tt.workspace)
			h.Chats = []chat.Chat{{ID: "c1", Workspace: "home1"}}
			h.Nodes = append(h.Nodes, node.Node{ID: "w1", Kind: node.KindWorkspace, ParentID: tt.parent})

			got := Classify(h)

			assert.Equal(t, tt.want, classOf(got, "w1"))
			assert.Equal(t, rowpkg.FatePlaced, fateOf(got, "w1"))
		})
	}
}

func TestClassify_ProjectAndRepoShapes(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(h *Home)
		id     string
		want   rowpkg.Class
	}{
		{"project", func(*Home) {}, "p1", rowpkg.ClassProject},
		{"deleting project", func(h *Home) { h.Projects[0].Deleting = true }, "p1", rowpkg.ClassDeletingProject},
		{"home workspace", func(*Home) {}, "home1", rowpkg.ClassHomeWorkspace},
		{"repo", func(*Home) {}, "r1", rowpkg.ClassRepo},
		{"deleting repo", func(h *Home) { h.Repos[0].Deleting = true }, "r1", rowpkg.ClassDeletingRepo},
		{"repo outside the project path", func(h *Home) { h.Repos[0].Path = "/elsewhere/r1" }, "r1", rowpkg.ClassRepoOutsidePath},
		{"repo beside the project path", func(h *Home) { h.Repos[0].Path = "/code/p1-sibling" }, "r1", rowpkg.ClassRepoOutsidePath},
		{"repo at the project path", func(h *Home) { h.Repos[0].Path = "/code/p1" }, "r1", rowpkg.ClassRepo},
		{"repo in a user folder", func(h *Home) {
			h.Folders = []node.Folder{{ID: "f1", Name: "Work", HomeID: "home1"}}
			h.Nodes = []node.Node{{ID: "f1", Kind: node.KindFolder}, {ID: "r1", Kind: node.KindRepo, ParentID: "f1"}}
		}, "r1", rowpkg.ClassRepoInUserFolder},
		{"user folder", func(h *Home) {
			h.Folders = []node.Folder{{ID: "f1", Name: "Work", HomeID: "home1"}}
			h.Nodes = append(h.Nodes, node.Node{ID: "f1", Kind: node.KindFolder})
		}, "f1", rowpkg.ClassUserFolder},
		{"chat", func(h *Home) {
			h.Chats = []chat.Chat{{ID: "c1", Workspace: "home1"}}
		}, "c1", rowpkg.ClassChat},
		{"chat whose history does not replay", func(h *Home) { h.UnreadChats = []string{"c9"} }, "c9", rowpkg.ClassUnknown},
		{"node of an unknown kind", func(h *Home) {
			h.Nodes = append(h.Nodes, node.Node{ID: "x1", Kind: "widget", ParentID: "r1"})
		}, "x1", rowpkg.ClassUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := baseHome()
			tt.mutate(&h)

			got := Classify(h)

			assert.Equal(t, tt.want, classOf(got, tt.id))
		})
	}
}

func TestClassify_Fates(t *testing.T) {
	h := baseHome()
	h.Chats = []chat.Chat{
		{ID: "c-ok", Workspace: "home1"},
		{ID: "c-orphan", Workspace: "home1", Placement: node.Placement{ParentID: "gone", Order: 2}},
		{ID: "c-loose"},
	}
	h.Nodes = append(h.Nodes,
		node.Node{ID: "ghost", Kind: node.KindWorkspace},
		node.Node{ID: "x1", Kind: "widget", ParentID: "gone"},
		node.Node{ID: "x2", Kind: "widget", ParentID: "r1"},
	)

	got := Classify(h)

	assert.Equal(t, rowpkg.FatePlaced, fateOf(got, "c-ok"))
	assert.Equal(t, rowpkg.FateRehungToRoot, fateOf(got, "c-orphan"), "a parent nothing names hangs at the Space root")
	assert.Equal(t, rowpkg.FateUnplaced, fateOf(got, "c-loose"))
	assert.Equal(t, rowpkg.FateDroppedOrphan, fateOf(got, "ghost"))
	assert.Equal(t, rowpkg.ClassOrphan, classOf(got, "ghost"))
	assert.Equal(t, 1, got.ClassCounts()[rowpkg.ClassOrphan])
	assert.Equal(t, rowpkg.FateRehungToRoot, fateOf(got, "x1"), "an unknown shape is rehung, never dropped")
	assert.Equal(t, rowpkg.FatePlaced, fateOf(got, "x2"))
}

func TestClassify_EveryRowOfTheHomeIsClassified(t *testing.T) {
	h := baseHome()
	h.Chats = []chat.Chat{{ID: "c1", Workspace: "home1"}}
	h.UnreadChats = []string{"c9"}

	got := Classify(h)

	assert.ElementsMatch(t, []string{"p1", "home1", "r1", "c1", "c9"}, rowIDs(got))
}

func rowIDs(
	snapshot Snapshot,
) (
	ids []string,
) {
	for _, row := range snapshot.Rows {
		ids = append(ids, row.ID)
	}
	return ids
}
