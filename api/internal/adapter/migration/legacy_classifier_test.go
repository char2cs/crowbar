package migration_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func epoch() time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}

func classOf(
	snapshot migration.LegacySnapshot,
	id string,
) (
	class migration.LegacyClass,
) {
	for _, row := range snapshot.Rows {
		if row.ID == id {
			return row.Class
		}
	}
	return ""
}

func fateOf(
	snapshot migration.LegacySnapshot,
	id string,
) (
	fate migration.LegacyFate,
) {
	for _, row := range snapshot.Rows {
		if row.ID == id {
			return row.Fate
		}
	}
	return ""
}

func baseHome() migration.LegacyHome {
	return migration.LegacyHome{
		Projects: []domain.Project{{ID: "p1", Path: "/code/p1"}},
		Workspaces: []domain.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: domain.WorkspaceKindHome, CreatedAt: epoch()},
		},
		Repos: []domain.Repository{{ID: "r1", ProjectID: "p1", Path: "/code/p1/r1"}},
		Nodes: []tree.Node{{ID: "r1", Kind: tree.KindRepo}},
	}
}

func TestClassify_WorkspaceShapes(t *testing.T) {
	tests := []struct {
		name      string
		workspace domain.Workspace
		parent    string
		want      migration.LegacyClass
	}{
		{"provisioned_workspace", domain.Workspace{Provisioning: domain.WorkspaceProvisioned}, "r1", migration.ClassProvisioned},
		{"default checkout", domain.Workspace{IsDefault: true, Provisioning: domain.WorkspaceShared}, "r1", migration.ClassDefaultCheckout},
		{"held placeholder", domain.Workspace{Provisioning: domain.WorkspacePlaceholder, HeldByPath: "/other"}, "r1", migration.ClassHeldPlaceholder},
		{"unheld placeholder", domain.Workspace{Provisioning: domain.WorkspacePlaceholder}, "r1", migration.ClassUnheldPlaceholder},
		{"deleted tombstone", domain.Workspace{Status: domain.WorkspaceStatusDeleted}, "r1", migration.ClassDeletedWorkspace},
		{"under a chat", domain.Workspace{Provisioning: domain.WorkspaceProvisioned}, "c1", migration.ClassWorkspaceUnderChat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := baseHome()
			tt.workspace.ID, tt.workspace.ProjectID, tt.workspace.RepoID = "w1", "p1", "r1"
			h.Workspaces = append(h.Workspaces, tt.workspace)
			h.Chats = []migration.LegacyChat{{ID: "c1", Workspace: "home1"}}
			h.Nodes = append(h.Nodes, tree.Node{ID: "w1", Kind: tree.KindWorkspace, ParentID: tt.parent})

			got := migration.Classify(h)

			assert.Equal(t, tt.want, classOf(got, "w1"))
			assert.Equal(t, migration.FatePlaced, fateOf(got, "w1"))
		})
	}
}

func TestClassify_ProjectAndRepoShapes(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(h *migration.LegacyHome)
		id     string
		want   migration.LegacyClass
	}{
		{"project", func(*migration.LegacyHome) {}, "p1", migration.ClassProject},
		{"deleting project", func(h *migration.LegacyHome) { h.Projects[0].Deleting = true }, "p1", migration.ClassDeletingProject},
		{"home workspace", func(*migration.LegacyHome) {}, "home1", migration.ClassHomeWorkspace},
		{"repo", func(*migration.LegacyHome) {}, "r1", migration.ClassRepo},
		{"deleting repo", func(h *migration.LegacyHome) { h.Repos[0].Deleting = true }, "r1", migration.ClassDeletingRepo},
		{"repo outside the project path", func(h *migration.LegacyHome) { h.Repos[0].Path = "/elsewhere/r1" }, "r1", migration.ClassRepoOutsidePath},
		{"repo beside the project path", func(h *migration.LegacyHome) { h.Repos[0].Path = "/code/p1-sibling" }, "r1", migration.ClassRepoOutsidePath},
		{"repo at the project path", func(h *migration.LegacyHome) { h.Repos[0].Path = "/code/p1" }, "r1", migration.ClassRepo},
		{"repo in a user folder", func(h *migration.LegacyHome) {
			h.Folders = []tree.Folder{{ID: "f1", Name: "Work", HomeID: "home1"}}
			h.Nodes = []tree.Node{{ID: "f1", Kind: tree.KindFolder}, {ID: "r1", Kind: tree.KindRepo, ParentID: "f1"}}
		}, "r1", migration.ClassRepoInUserFolder},
		{"user folder", func(h *migration.LegacyHome) {
			h.Folders = []tree.Folder{{ID: "f1", Name: "Work", HomeID: "home1"}}
			h.Nodes = append(h.Nodes, tree.Node{ID: "f1", Kind: tree.KindFolder})
		}, "f1", migration.ClassUserFolder},
		{"chat", func(h *migration.LegacyHome) {
			h.Chats = []migration.LegacyChat{{ID: "c1", Workspace: "home1"}}
		}, "c1", migration.ClassChat},
		{"chat whose history does not replay", func(h *migration.LegacyHome) { h.UnreadChats = []string{"c9"} }, "c9", migration.ClassUnknown},
		{"node of an unknown kind", func(h *migration.LegacyHome) {
			h.Nodes = append(h.Nodes, tree.Node{ID: "x1", Kind: "widget", ParentID: "r1"})
		}, "x1", migration.ClassUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := baseHome()
			tt.mutate(&h)

			got := migration.Classify(h)

			assert.Equal(t, tt.want, classOf(got, tt.id))
		})
	}
}

func TestClassify_Fates(t *testing.T) {
	h := baseHome()
	h.Chats = []migration.LegacyChat{
		{ID: "c-ok", Workspace: "home1"},
		{ID: "c-orphan", Workspace: "home1", Placement: tree.Placement{ParentID: "gone", Order: 2}},
		{ID: "c-loose"},
	}
	h.Nodes = append(h.Nodes,
		tree.Node{ID: "ghost", Kind: tree.KindWorkspace},
		tree.Node{ID: "x1", Kind: "widget", ParentID: "gone"},
		tree.Node{ID: "x2", Kind: "widget", ParentID: "r1"},
	)

	got := migration.Classify(h)

	assert.Equal(t, migration.FatePlaced, fateOf(got, "c-ok"))
	assert.Equal(t, migration.FateRehungToRoot, fateOf(got, "c-orphan"), "a parent nothing names hangs at the Space root")
	assert.Equal(t, migration.FateUnplaced, fateOf(got, "c-loose"))
	assert.Equal(t, migration.FateDroppedOrphan, fateOf(got, "ghost"))
	assert.Equal(t, migration.ClassOrphan, classOf(got, "ghost"))
	assert.Equal(t, 1, got.ClassCounts()[migration.ClassOrphan])
	assert.Equal(t, migration.FateRehungToRoot, fateOf(got, "x1"), "an unknown shape is rehung, never dropped")
	assert.Equal(t, migration.FatePlaced, fateOf(got, "x2"))
}

func TestClassify_EveryRowOfTheHomeIsClassified(t *testing.T) {
	h := baseHome()
	h.Chats = []migration.LegacyChat{{ID: "c1", Workspace: "home1"}}
	h.UnreadChats = []string{"c9"}

	got := migration.Classify(h)

	assert.ElementsMatch(t, []string{"p1", "home1", "r1", "c1", "c9"}, rowIDs(got))
}

func rowIDs(
	snapshot migration.LegacySnapshot,
) (
	ids []string,
) {
	for _, row := range snapshot.Rows {
		ids = append(ids, row.ID)
	}
	return ids
}
