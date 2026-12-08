package migration_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_KeepsTheParentAndOrderOfEachNode(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := writeFolders(t, h, newFoldersCorpus(t, h))

	tests := []struct {
		name   string
		id     string
		parent string
		order  int
	}{
		{"a repo inside a user folder stays in it", "r1", "f1", 3},
		{"a repo at the root stays there", "r3", "", 4},
		{"a worktree forked from the main checkout hangs from the repo folder", "w1", "r1", 1},
		{"a placeholder keeps its order under the repo", "w5", "r1", 5},
		{"a repo that is its own Space sits at that Space's root", "r2", "", 1},
		{"a worktree of an outside repo hangs from that repo's folder", "w10", "r2", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := written.folders[tt.id]
			assert.Equal(t, tt.parent, got.Parent)
			assert.Equal(t, tt.order, got.Order)
		})
	}
}

func TestFoldersImpl_FlattensAWorkspaceUnderAChatRightAfterThatChat(t *testing.T) {
	tests := []struct {
		name   string
		shape  func(migration.LegacyHome) migration.LegacyHome
		parent string
		order  int
	}{
		{"a chat of the main checkout puts it in the repo folder after the chat", unchanged, "r1", 9},
		{"a chat nested under another chat puts it after the outermost chat", nestedChatHome, "r1", 21},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			corpus := newFoldersCorpus(t, h)
			corpus.home = tt.shape(corpus.home)

			written := writeFolders(t, h, corpus)

			assert.Equal(t, tt.parent, written.folders["w8"].Parent)
			assert.Equal(t, tt.order, written.folders["w8"].Order)
		})
	}
}

func nestedChatHome(
	legacy migration.LegacyHome,
) migration.LegacyHome {
	legacy.Nodes = slices.DeleteFunc(legacy.Nodes, func(n tree.Node) bool { return n.ID == "c4" })
	legacy.Nodes = append(legacy.Nodes,
		tree.Node{ID: "c5", Kind: tree.KindChat, ParentID: "dw1", Order: 20},
		tree.Node{ID: "c4", Kind: tree.KindChat, ParentID: "c5", Order: 8},
	)
	legacy.Chats = []migration.LegacyChat{
		{ID: "c5", Workspace: "dw1", Placement: tree.Placement{ParentID: "dw1", Order: 20}},
		{ID: "c4", Workspace: "dw1", Placement: tree.Placement{ParentID: "c5", Order: 8}},
	}
	return legacy
}

func unchanged(
	legacy migration.LegacyHome,
) migration.LegacyHome {
	return legacy
}
