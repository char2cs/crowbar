package classifier

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

func epoch() time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}

func classOf(
	snapshot snapshot.Snapshot,
	id string,
) (
	class snapshot.Class,
) {
	for _, row := range snapshot.Rows {
		if row.ID == id {
			return row.Class
		}
	}
	return ""
}

func fateOf(
	snapshot snapshot.Snapshot,
	id string,
) (
	fate snapshot.Fate,
) {
	for _, row := range snapshot.Rows {
		if row.ID == id {
			return row.Fate
		}
	}
	return ""
}

func baseHome() snapshot.Home {
	return snapshot.Home{
		Projects: []legacy.Project{{ID: "p1", Path: "/code/p1"}},
		Workspaces: []legacy.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: legacy.KindHome, CreatedAt: epoch()},
		},
		Repos: []legacy.Repository{{ID: "r1", ProjectID: "p1", Path: "/code/p1/r1"}},
		Nodes: []tree.Node{{ID: "r1", Kind: tree.KindRepo}},
	}
}

func TestClassify_WorkspaceShapes(t *testing.T) {
	tests := []struct {
		name      string
		workspace legacy.Workspace
		parent    string
		want      snapshot.Class
	}{
		{"provisioned_workspace", legacy.Workspace{Provisioning: legacy.Provisioned}, "r1", snapshot.ClassProvisioned},
		{"default checkout", legacy.Workspace{IsDefault: true, Provisioning: legacy.Shared}, "r1", snapshot.ClassDefaultCheckout},
		{"held placeholder", legacy.Workspace{Provisioning: legacy.Placeholder, HeldByPath: "/other"}, "r1", snapshot.ClassHeldPlaceholder},
		{"unheld placeholder", legacy.Workspace{Provisioning: legacy.Placeholder}, "r1", snapshot.ClassUnheldPlaceholder},
		{"deleted tombstone", legacy.Workspace{Status: legacy.StatusDeleted}, "r1", snapshot.ClassDeletedWorkspace},
		{"under a chat", legacy.Workspace{Provisioning: legacy.Provisioned}, "c1", snapshot.ClassWorkspaceUnderChat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := baseHome()
			tt.workspace.ID, tt.workspace.ProjectID, tt.workspace.RepositoryID = "w1", "p1", "r1"
			h.Workspaces = append(h.Workspaces, tt.workspace)
			h.Chats = []tree.Chat{{ID: "c1", Workspace: "home1"}}
			h.Nodes = append(h.Nodes, tree.Node{ID: "w1", Kind: tree.KindWorkspace, ParentID: tt.parent})

			got := Classify(h)

			assert.Equal(t, tt.want, classOf(got, "w1"))
			assert.Equal(t, snapshot.FatePlaced, fateOf(got, "w1"))
		})
	}
}

func TestClassify_ProjectAndRepoShapes(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(h *snapshot.Home)
		id     string
		want   snapshot.Class
	}{
		{"project", func(*snapshot.Home) {}, "p1", snapshot.ClassProject},
		{"deleting project", func(h *snapshot.Home) { h.Projects[0].Deleting = true }, "p1", snapshot.ClassDeletingProject},
		{"home workspace", func(*snapshot.Home) {}, "home1", snapshot.ClassHomeWorkspace},
		{"repo", func(*snapshot.Home) {}, "r1", snapshot.ClassRepo},
		{"deleting repo", func(h *snapshot.Home) { h.Repos[0].Deleting = true }, "r1", snapshot.ClassDeletingRepo},
		{"repo outside the project path", func(h *snapshot.Home) { h.Repos[0].Path = "/elsewhere/r1" }, "r1", snapshot.ClassRepoOutsidePath},
		{"repo beside the project path", func(h *snapshot.Home) { h.Repos[0].Path = "/code/p1-sibling" }, "r1", snapshot.ClassRepoOutsidePath},
		{"repo at the project path", func(h *snapshot.Home) { h.Repos[0].Path = "/code/p1" }, "r1", snapshot.ClassRepo},
		{"repo in a user folder", func(h *snapshot.Home) {
			h.Folders = []tree.Folder{{ID: "f1", Name: "Work", HomeID: "home1"}}
			h.Nodes = []tree.Node{{ID: "f1", Kind: tree.KindFolder}, {ID: "r1", Kind: tree.KindRepo, ParentID: "f1"}}
		}, "r1", snapshot.ClassRepoInUserFolder},
		{"user folder", func(h *snapshot.Home) {
			h.Folders = []tree.Folder{{ID: "f1", Name: "Work", HomeID: "home1"}}
			h.Nodes = append(h.Nodes, tree.Node{ID: "f1", Kind: tree.KindFolder})
		}, "f1", snapshot.ClassUserFolder},
		{"chat", func(h *snapshot.Home) {
			h.Chats = []tree.Chat{{ID: "c1", Workspace: "home1"}}
		}, "c1", snapshot.ClassChat},
		{"chat whose history does not replay", func(h *snapshot.Home) { h.UnreadChats = []string{"c9"} }, "c9", snapshot.ClassUnknown},
		{"node of an unknown kind", func(h *snapshot.Home) {
			h.Nodes = append(h.Nodes, tree.Node{ID: "x1", Kind: "widget", ParentID: "r1"})
		}, "x1", snapshot.ClassUnknown},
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
	h.Chats = []tree.Chat{
		{ID: "c-ok", Workspace: "home1"},
		{ID: "c-orphan", Workspace: "home1", Placement: tree.Placement{ParentID: "gone", Order: 2}},
		{ID: "c-loose"},
	}
	h.Nodes = append(h.Nodes,
		tree.Node{ID: "ghost", Kind: tree.KindWorkspace},
		tree.Node{ID: "x1", Kind: "widget", ParentID: "gone"},
		tree.Node{ID: "x2", Kind: "widget", ParentID: "r1"},
	)

	got := Classify(h)

	assert.Equal(t, snapshot.FatePlaced, fateOf(got, "c-ok"))
	assert.Equal(t, snapshot.FateRehungToRoot, fateOf(got, "c-orphan"), "a parent nothing names hangs at the Space root")
	assert.Equal(t, snapshot.FateUnplaced, fateOf(got, "c-loose"))
	assert.Equal(t, snapshot.FateDroppedOrphan, fateOf(got, "ghost"))
	assert.Equal(t, snapshot.ClassOrphan, classOf(got, "ghost"))
	assert.Equal(t, 1, got.ClassCounts()[snapshot.ClassOrphan])
	assert.Equal(t, snapshot.FateRehungToRoot, fateOf(got, "x1"), "an unknown shape is rehung, never dropped")
	assert.Equal(t, snapshot.FatePlaced, fateOf(got, "x2"))
}

func TestClassify_EveryRowOfTheHomeIsClassified(t *testing.T) {
	h := baseHome()
	h.Chats = []tree.Chat{{ID: "c1", Workspace: "home1"}}
	h.UnreadChats = []string{"c9"}

	got := Classify(h)

	assert.ElementsMatch(t, []string{"p1", "home1", "r1", "c1", "c9"}, rowIDs(got))
}

func rowIDs(
	snapshot snapshot.Snapshot,
) (
	ids []string,
) {
	for _, row := range snapshot.Rows {
		ids = append(ids, row.ID)
	}
	return ids
}
