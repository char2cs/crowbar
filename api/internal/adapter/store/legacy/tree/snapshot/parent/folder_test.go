package parent_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_KeepsTheParentAndOrderOfEachNode(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := WriteFolders(t, h, foldercorpus.NewFoldersCorpus(t, h))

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
			corpus := foldercorpus.NewFoldersCorpus(t, h)
			corpus.Home = tt.shape(corpus.Home)

			written := WriteFolders(t, h, corpus)

			assert.Equal(t, tt.parent, written.Folders["w8"].Parent)
			assert.Equal(t, tt.order, written.Folders["w8"].Order)
		})
	}
}

func nestedChatHome(
	legacy snapshot.Home,
) snapshot.Home {
	legacy.Nodes = slices.DeleteFunc(legacy.Nodes, func(n tree.Node) bool { return n.ID == "c4" })
	legacy.Nodes = append(legacy.Nodes,
		tree.Node{ID: "c5", Kind: tree.KindChat, ParentID: "dw1", Order: 20},
		tree.Node{ID: "c4", Kind: tree.KindChat, ParentID: "c5", Order: 8},
	)
	legacy.Chats = []tree.Chat{
		{ID: "c5", Workspace: "dw1", Placement: tree.Placement{ParentID: "dw1", Order: 20}},
		{ID: "c4", Workspace: "dw1", Placement: tree.Placement{ParentID: "c5", Order: 8}},
	}
	return legacy
}

func unchanged(
	legacy snapshot.Home,
) snapshot.Home {
	return legacy
}

func TestFoldersImpl_PlacesUserFoldersByWhatTheirParentBecomes(t *testing.T) {
	written := foldercorpus.NewRecordedFolders()
	h := testutil.FixtureHome(t)

	require.NoError(t, RunFolders(t, h, parentsHome(), foldercorpus.RecordedChats{}, written))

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

type discardPending struct{}

func (discardPending) Open(
	context.Context,
	home.Home,
) (
	interface {
		PutFolder(
			ctx context.Context,
			write intake.Write,
		) error
		MintThread(
			ctx context.Context,
			thread intake.Minted,
		) error
		PutOperation(
			ctx context.Context,
			op operation.Operation,
		) error
		Close() error
	},
	error,
) {
	return discardPending{}, nil
}

func (discardPending) PutFolder(
	context.Context,
	intake.Write,
) error {
	return nil
}

func (discardPending) MintThread(
	context.Context,
	intake.Minted,
) error {
	return nil
}

func (discardPending) PutOperation(
	context.Context,
	operation.Operation,
) error {
	return nil
}

func (discardPending) Close() error {
	return nil
}

func (discardPending) Now() time.Time {
	return time.Time{}
}

func RunFolders(
	t *testing.T,
	h home.Home,
	legacyFacts snapshot.Home,
	chats foldercorpus.RecordedChats,
	destination interface {
		Open(
			ctx context.Context,
			h home.Home,
		) (
			interface {
				PutFolder(
					ctx context.Context,
					write intake.Write,
				) error
				MintThread(
					ctx context.Context,
					thread intake.Minted,
				) error
				Close() error
			},
			error,
		)
	},
) error {
	t.Helper()
	return viewhome.RunSteps(t, h, apply.Routines{
		viewhome.FoldersStep: migration.ImplsOver(
			migration.ImplArgs{Folders: destination, Pending: discardPending{}, Clock: discardPending{}},
			migration.LegacySources{Snapshots: spacecorpus.SnapshotSource{Home: legacyFacts}, Chats: chats},
		)[viewhome.FoldersStep],
	})
}

func WriteFolders(
	t *testing.T,
	h home.Home,
	corpus foldercorpus.FoldersCorpus,
) *foldercorpus.RecordedFolders {
	t.Helper()
	written := foldercorpus.NewRecordedFolders()
	require.NoError(t, RunFolders(t, h, corpus.Home, corpus.Chats, written))
	return written
}

func RunSpaces(
	t *testing.T,
	h home.Home,
	source spacecorpus.SnapshotSource,
	destination interface {
		Open(
			ctx context.Context,
			h home.Home,
		) (
			interface {
				PutSpace(
					ctx context.Context,
					s space.Space,
				) error
				PutFolder(
					ctx context.Context,
					f folder.Folder,
				) error
				Close() error
			},
			error,
		)
	},
) error {
	t.Helper()
	return viewhome.RunSteps(t, h, apply.Routines{
		viewhome.SpacesStep: migration.ImplsOver(
			migration.ImplArgs{Spaces: destination},
			migration.LegacySources{Snapshots: source},
		)[viewhome.SpacesStep],
	})
}
