package folderfix

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	folderplanfolder "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errFolderRefused = errors.New("destination refused the folder")

func NewRecordedFolders() *RecordedFolders {
	return &RecordedFolders{
		Folders:     map[string]folder.Folder{},
		Allocations: map[string]string{},
		Icons:       map[string][]byte{},
		Threads:     map[thread.ID]intake.Minted{},
	}
}

func RunFolders(
	t *testing.T,
	h home.Home,
	legacy snapshot.Home,
	chats RecordedChats,
	destination folderplanfolder.Destination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = apply.Routine{Apply: spacefix.SkipStep}
	}
	impls[catalog.Folders] = folderplanfolder.Impl(spacefix.SnapshotSource{Home: legacy}, chats, destination)
	return fixture.RunAll(context.Background(), sess, impls)
}

func NewFoldersCorpus(
	t *testing.T,
	h home.Home,
) (
	corpus FoldersCorpus,
) {
	t.Helper()
	live := t.TempDir()
	corpus = FoldersCorpus{Live: live, Missing: filepath.Join(live, "gone"), Icon: []byte("png-bytes")}
	for _, name := range []string{"w1", "w8", "w10", "w11"} {
		require.NoError(t, os.MkdirAll(filepath.Join(live, name), 0o700))
	}
	iconPath := filepath.Join(h.Root(), "projects", "p1", "r3", "icon")
	require.NoError(t, os.MkdirAll(filepath.Dir(iconPath), 0o700))
	require.NoError(t, os.WriteFile(iconPath, corpus.Icon, 0o600))
	managed := filepath.Join(h.Root(), "projects", "p1", "r1", "x", "worktree")
	corpus.Home = foldersLegacyHome(corpus, managed)
	corpus.Chats = RecordedChats{Records: foldersChats()}
	return corpus
}

func foldersLegacyHome(
	corpus FoldersCorpus,
	managed string,
) snapshot.Home {
	return snapshot.Home{
		Projects:   []legacy.Project{{ID: "p1", Name: "Alpha", Path: "/code/p1"}},
		Workspaces: foldersWorkspaces(corpus, managed),
		Repos: []legacy.Repository{
			{ID: "r1", ProjectID: "p1", Name: "app", Path: "/code/p1/app", AvatarEmoji: "🧪"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
			{ID: "r3", ProjectID: "p1", Name: "lib", Path: "/code/p1/lib", AvatarHasIcon: true},
		},
		Nodes:   foldersNodes(),
		Folders: []tree.Folder{{ID: "f1", Name: "Docs", HomeID: "home1"}},
		Chats:   []tree.Chat{{ID: "c4", Workspace: "dw1", Placement: tree.Placement{ParentID: "dw1", Order: 8}}},
	}
}

func foldersWorkspaces(
	corpus FoldersCorpus,
	managed string,
) []legacy.Workspace {
	live := corpus.Live
	return []legacy.Workspace{
		{ID: "home1", ProjectID: "p1", Kind: legacy.KindHome},
		{ID: "dw1", RepositoryID: "r1", ProjectID: "p1", RefName: "main", IsDefault: true, Provisioning: legacy.Shared},
		{ID: "w1", RepositoryID: "r1", ProjectID: "p1", RefName: "feat", CheckoutPath: filepath.Join(live, "w1"), Provisioning: legacy.Provisioned},
		{ID: "w2", RepositoryID: "r1", ProjectID: "p1", RefName: "old", CheckoutPath: corpus.Missing, Provisioning: legacy.Provisioned},
		{ID: "w3", RepositoryID: "r1", ProjectID: "p1", RefName: "release", Status: legacy.StatusLocked, HeldByPath: "/code/p1/main", Provisioning: legacy.Placeholder},
		{ID: "w4", RepositoryID: "r1", ProjectID: "p1", RefName: "hotfix", HeldByPath: "/code/p1/main", Provisioning: legacy.Placeholder},
		{ID: "w5", RepositoryID: "r1", ProjectID: "p1", RefName: "stable", Status: legacy.StatusLocked, HeldByPath: "/elsewhere/checkout", Provisioning: legacy.Placeholder},
		{ID: "w6", RepositoryID: "r1", ProjectID: "p1", RefName: "managed", HeldByPath: managed, Provisioning: legacy.Placeholder},
		{ID: "w7", RepositoryID: "r1", ProjectID: "p1", RefName: "lts", Status: legacy.StatusLocked, Provisioning: legacy.Placeholder},
		{ID: "w8", RepositoryID: "r1", ProjectID: "p1", RefName: "nested", CheckoutPath: filepath.Join(live, "w8"), Provisioning: legacy.Provisioned},
		{ID: "w9", RepositoryID: "r1", ProjectID: "p1", RefName: "dead", Status: legacy.StatusDeleted, Provisioning: legacy.Provisioned},
		{ID: "w11", RepositoryID: "r1", ProjectID: "p1", RefName: "orphaned", CheckoutPath: filepath.Join(live, "w11"), Provisioning: legacy.Provisioned},
		{ID: "dw2", RepositoryID: "r2", ProjectID: "p1", RefName: "main", IsDefault: true, Provisioning: legacy.Shared},
		{ID: "w10", RepositoryID: "r2", ProjectID: "p1", RefName: "side", CheckoutPath: filepath.Join(live, "w10"), Provisioning: legacy.Provisioned},
	}
}

func foldersNodes() []tree.Node {
	return []tree.Node{
		{ID: "home1", Kind: tree.KindWorkspace},
		{ID: "f1", Kind: tree.KindFolder, Order: 0},
		{ID: "r1", Kind: tree.KindRepo, ParentID: "f1", Order: 3},
		{ID: "r2", Kind: tree.KindRepo, Order: 1},
		{ID: "r3", Kind: tree.KindRepo, Order: 4},
		{ID: "dw1", Kind: tree.KindWorkspace, ParentID: "r1", Order: 0},
		{ID: "w1", Kind: tree.KindWorkspace, ParentID: "dw1", Order: 1},
		{ID: "w2", Kind: tree.KindWorkspace, ParentID: "r1", Order: 2},
		{ID: "w3", Kind: tree.KindWorkspace, ParentID: "r1", Order: 3},
		{ID: "w4", Kind: tree.KindWorkspace, ParentID: "r1", Order: 4},
		{ID: "w5", Kind: tree.KindWorkspace, ParentID: "r1", Order: 5},
		{ID: "w6", Kind: tree.KindWorkspace, ParentID: "r1", Order: 6},
		{ID: "w7", Kind: tree.KindWorkspace, ParentID: "r1", Order: 7},
		{ID: "c4", Kind: tree.KindChat, ParentID: "dw1", Order: 8},
		{ID: "w8", Kind: tree.KindWorkspace, ParentID: "c4", Order: 0},
		{ID: "w9", Kind: tree.KindWorkspace, ParentID: "r1", Order: 9},
		{ID: "w11", Kind: tree.KindWorkspace, ParentID: "ghost", Order: 10},
		{ID: "dw2", Kind: tree.KindWorkspace, ParentID: "r2", Order: 0},
		{ID: "w10", Kind: tree.KindWorkspace, ParentID: "dw2", Order: 1},
	}
}

func foldersChats() []legacy.ChatRecord {
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return []legacy.ChatRecord{
		{ID: "c1", WorkspaceRef: "dw1", IsWorkspaceOwner: true, CreatedAt: first},
		{ID: "c2", WorkspaceRef: "w1", IsWorkspaceOwner: true, CreatedAt: first},
		{ID: "c3a", WorkspaceRef: "w3", Type: "chat", CreatedAt: first},
		{ID: "c3", WorkspaceRef: "w3", Type: legacy.TypeLead, CreatedAt: first.Add(time.Hour)},
		{ID: "c4", WorkspaceRef: "dw1", CreatedAt: first},
	}
}

func WriteFolders(
	t *testing.T,
	h home.Home,
	corpus FoldersCorpus,
) *RecordedFolders {
	t.Helper()
	written := NewRecordedFolders()
	require.NoError(t, RunFolders(t, h, corpus.Home, corpus.Chats, written))
	return written
}
