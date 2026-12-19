package parent_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_KeepsTheParentAndOrderOfEachNode(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := folderfix.WriteFolders(t, h, folderfix.NewFoldersCorpus(t, h))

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
			got := written.Folders[tt.id]
			assert.Equal(t, tt.parent, got.Parent)
			assert.Equal(t, tt.order, got.Order)
		})
	}
}

func TestFoldersImpl_FlattensAWorkspaceUnderAChatRightAfterThatChat(t *testing.T) {
	tests := []struct {
		name   string
		shape  func(snapshot.Home) snapshot.Home
		parent string
		order  int
	}{
		{"a chat of the main checkout puts it in the repo folder after the chat", unchanged, "r1", 9},
		{"a chat nested under another chat puts it after the outermost chat", nestedChatHome, "r1", 21},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			corpus := folderfix.NewFoldersCorpus(t, h)
			corpus.Home = tt.shape(corpus.Home)

			written := folderfix.WriteFolders(t, h, corpus)

			assert.Equal(t, tt.parent, written.Folders["w8"].Parent)
			assert.Equal(t, tt.order, written.Folders["w8"].Order)
		})
	}
}

func nestedChatHome(
	legacy snapshot.Home,
) snapshot.Home {
	legacy.Nodes = slices.DeleteFunc(legacy.Nodes, func(n node.Node) bool { return n.ID == "c4" })
	legacy.Nodes = append(legacy.Nodes,
		node.Node{ID: "c5", Kind: node.KindChat, ParentID: "dw1", Order: 20},
		node.Node{ID: "c4", Kind: node.KindChat, ParentID: "c5", Order: 8},
	)
	legacy.Chats = []chat.Chat{
		{ID: "c5", Workspace: "dw1", Placement: node.Placement{ParentID: "dw1", Order: 20}},
		{ID: "c4", Workspace: "dw1", Placement: node.Placement{ParentID: "c5", Order: 8}},
	}
	return legacy
}

func unchanged(
	legacy snapshot.Home,
) snapshot.Home {
	return legacy
}

func TestFoldersImpl_PlacesUserFoldersByWhatTheirParentBecomes(t *testing.T) {
	written := folderfix.NewRecordedFolders()
	h := testutil.FixtureHome(t)

	require.NoError(t, folderfix.RunFolders(t, h, parentsHome(), folderfix.RecordedChats{}, written))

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
			got := written.Folders[tt.id]
			assert.Equal(t, "p1", got.Space)
			assert.Equal(t, tt.parent, got.Parent)
			assert.Less(t, slices.Index(written.Puts, "folder:"+tt.parent), slices.Index(written.Puts, "folder:"+tt.id))
		})
	}
	assert.NotContains(t, written.Folders, "under-home")
}
