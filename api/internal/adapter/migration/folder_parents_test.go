package migration

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		shape  func(LegacyHome) LegacyHome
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
	legacy LegacyHome,
) LegacyHome {
	legacy.Nodes = slices.DeleteFunc(legacy.Nodes, func(n tree.Node) bool { return n.ID == "c4" })
	legacy.Nodes = append(legacy.Nodes,
		tree.Node{ID: "c5", Kind: tree.KindChat, ParentID: "dw1", Order: 20},
		tree.Node{ID: "c4", Kind: tree.KindChat, ParentID: "c5", Order: 8},
	)
	legacy.Chats = []LegacyChat{
		{ID: "c5", Workspace: "dw1", Placement: tree.Placement{ParentID: "dw1", Order: 20}},
		{ID: "c4", Workspace: "dw1", Placement: tree.Placement{ParentID: "c5", Order: 8}},
	}
	return legacy
}

func unchanged(
	legacy LegacyHome,
) LegacyHome {
	return legacy
}

func TestFoldersImpl_PlacesUserFoldersByWhatTheirParentBecomes(t *testing.T) {
	written := newRecordedFolders()
	h := testutil.FixtureHome(t)

	require.NoError(t, runFolders(t, h, parentsHome(), recordedChats{}, written))

	tests := []struct {
		name   string
		id     string
		parent string
	}{
		{"a repo stays the parent as a folder of the same id", "under-repo", "r1"},
		{"the default checkout is merged into its repo", "under-checkout", "r1"},
		{"a worktree stays the parent as a folder of the same id", "under-worktree", "wtree"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := written.folders[tt.id]
			assert.Equal(t, "p1", got.Space)
			assert.Equal(t, tt.parent, got.Parent)
			assert.Less(t, slices.Index(written.puts, "folder:"+tt.parent), slices.Index(written.puts, "folder:"+tt.id))
		})
	}
	assert.NotContains(t, written.folders, "under-home")
}
