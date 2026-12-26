package classifier

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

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
	snap snapshot.Snapshot,
) (
	ids []string,
) {
	for _, row := range snap.Rows {
		ids = append(ids, row.ID)
	}
	return ids
}
