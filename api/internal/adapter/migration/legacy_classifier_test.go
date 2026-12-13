package migration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func epoch() time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}

func classOf(
	snapshot LegacySnapshot,
	id string,
) (
	class LegacyClass,
) {
	for _, row := range snapshot.Rows {
		if row.ID == id {
			return row.Class
		}
	}
	return ""
}

func fateOf(
	snapshot LegacySnapshot,
	id string,
) (
	fate LegacyFate,
) {
	for _, row := range snapshot.Rows {
		if row.ID == id {
			return row.Fate
		}
	}
	return ""
}

func baseHome() LegacyHome {
	return LegacyHome{
		Projects: []legacyProject{{ID: "p1", Path: "/code/p1"}},
		Workspaces: []legacyWorkspace{
			{ID: "home1", ProjectID: "p1", Kind: legacyKindHome, CreatedAt: epoch()},
		},
		Repos: []legacyRepository{{ID: "r1", ProjectID: "p1", Path: "/code/p1/r1"}},
		Nodes: []tree.Node{{ID: "r1", Kind: tree.KindRepo}},
	}
}

func TestClassify_WorkspaceShapes(t *testing.T) {
	tests := []struct {
		name      string
		workspace legacyWorkspace
		parent    string
		want      LegacyClass
	}{
		{"provisioned_workspace", legacyWorkspace{Provisioning: legacyProvisioned}, "r1", ClassProvisioned},
		{"default checkout", legacyWorkspace{IsDefault: true, Provisioning: legacyShared}, "r1", ClassDefaultCheckout},
		{"held placeholder", legacyWorkspace{Provisioning: legacyPlaceholder, HeldByPath: "/other"}, "r1", ClassHeldPlaceholder},
		{"unheld placeholder", legacyWorkspace{Provisioning: legacyPlaceholder}, "r1", ClassUnheldPlaceholder},
		{"deleted tombstone", legacyWorkspace{Status: legacyStatusDeleted}, "r1", ClassDeletedWorkspace},
		{"under a chat", legacyWorkspace{Provisioning: legacyProvisioned}, "c1", ClassWorkspaceUnderChat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := baseHome()
			tt.workspace.ID, tt.workspace.ProjectID, tt.workspace.RepositoryID = "w1", "p1", "r1"
			h.Workspaces = append(h.Workspaces, tt.workspace)
			h.Chats = []LegacyChat{{ID: "c1", Workspace: "home1"}}
			h.Nodes = append(h.Nodes, tree.Node{ID: "w1", Kind: tree.KindWorkspace, ParentID: tt.parent})

			got := Classify(h)

			assert.Equal(t, tt.want, classOf(got, "w1"))
			assert.Equal(t, FatePlaced, fateOf(got, "w1"))
		})
	}
}

func TestClassify_ProjectAndRepoShapes(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(h *LegacyHome)
		id     string
		want   LegacyClass
	}{
		{"project", func(*LegacyHome) {}, "p1", ClassProject},
		{"deleting project", func(h *LegacyHome) { h.Projects[0].Deleting = true }, "p1", ClassDeletingProject},
		{"home workspace", func(*LegacyHome) {}, "home1", ClassHomeWorkspace},
		{"repo", func(*LegacyHome) {}, "r1", ClassRepo},
		{"deleting repo", func(h *LegacyHome) { h.Repos[0].Deleting = true }, "r1", ClassDeletingRepo},
		{"repo outside the project path", func(h *LegacyHome) { h.Repos[0].Path = "/elsewhere/r1" }, "r1", ClassRepoOutsidePath},
		{"repo beside the project path", func(h *LegacyHome) { h.Repos[0].Path = "/code/p1-sibling" }, "r1", ClassRepoOutsidePath},
		{"repo at the project path", func(h *LegacyHome) { h.Repos[0].Path = "/code/p1" }, "r1", ClassRepo},
		{"repo in a user folder", func(h *LegacyHome) {
			h.Folders = []tree.Folder{{ID: "f1", Name: "Work", HomeID: "home1"}}
			h.Nodes = []tree.Node{{ID: "f1", Kind: tree.KindFolder}, {ID: "r1", Kind: tree.KindRepo, ParentID: "f1"}}
		}, "r1", ClassRepoInUserFolder},
		{"user folder", func(h *LegacyHome) {
			h.Folders = []tree.Folder{{ID: "f1", Name: "Work", HomeID: "home1"}}
			h.Nodes = append(h.Nodes, tree.Node{ID: "f1", Kind: tree.KindFolder})
		}, "f1", ClassUserFolder},
		{"chat", func(h *LegacyHome) {
			h.Chats = []LegacyChat{{ID: "c1", Workspace: "home1"}}
		}, "c1", ClassChat},
		{"chat whose history does not replay", func(h *LegacyHome) { h.UnreadChats = []string{"c9"} }, "c9", ClassUnknown},
		{"node of an unknown kind", func(h *LegacyHome) {
			h.Nodes = append(h.Nodes, tree.Node{ID: "x1", Kind: "widget", ParentID: "r1"})
		}, "x1", ClassUnknown},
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
	h.Chats = []LegacyChat{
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

	assert.Equal(t, FatePlaced, fateOf(got, "c-ok"))
	assert.Equal(t, FateRehungToRoot, fateOf(got, "c-orphan"), "a parent nothing names hangs at the Space root")
	assert.Equal(t, FateUnplaced, fateOf(got, "c-loose"))
	assert.Equal(t, FateDroppedOrphan, fateOf(got, "ghost"))
	assert.Equal(t, ClassOrphan, classOf(got, "ghost"))
	assert.Equal(t, 1, got.ClassCounts()[ClassOrphan])
	assert.Equal(t, FateRehungToRoot, fateOf(got, "x1"), "an unknown shape is rehung, never dropped")
	assert.Equal(t, FatePlaced, fateOf(got, "x2"))
}

func TestClassify_EveryRowOfTheHomeIsClassified(t *testing.T) {
	h := baseHome()
	h.Chats = []LegacyChat{{ID: "c1", Workspace: "home1"}}
	h.UnreadChats = []string{"c9"}

	got := Classify(h)

	assert.ElementsMatch(t, []string{"p1", "home1", "r1", "c1", "c9"}, rowIDs(got))
}

func rowIDs(
	snapshot LegacySnapshot,
) (
	ids []string,
) {
	for _, row := range snapshot.Rows {
		ids = append(ids, row.ID)
	}
	return ids
}
