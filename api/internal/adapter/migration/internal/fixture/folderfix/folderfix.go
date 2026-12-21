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
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/spacefix"
	folderpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errFolderRefused = errors.New("destination refused the folder")

func NewRecordedFolders() *RecordedFolders {
	return &RecordedFolders{
		Folders:     map[string]folder.Folder{},
		Allocations: map[string]string{},
		Icons:       map[string][]byte{},
		Threads:     map[thread.ID]folderpkg.Thread{},
	}
}

func RunFolders(
	t *testing.T,
	h home.Home,
	legacy snapshot.Home,
	chats RecordedChats,
	destination folderpkg.Destination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, setting.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = apply.Impl{Apply: spacefix.SkipStep}
	}
	impls[step.Folders] = folderpkg.Impl(spacefix.SnapshotSource{Home: legacy}, chats, destination)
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
		Projects:   []workspace.Project{{ID: "p1", Name: "Alpha", Path: "/code/p1"}},
		Workspaces: foldersWorkspaces(corpus, managed),
		Repos: []workspace.Repository{
			{ID: "r1", ProjectID: "p1", Name: "app", Path: "/code/p1/app", AvatarEmoji: "🧪"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
			{ID: "r3", ProjectID: "p1", Name: "lib", Path: "/code/p1/lib", AvatarHasIcon: true},
		},
		Nodes:   foldersNodes(),
		Folders: []node.Folder{{ID: "f1", Name: "Docs", HomeID: "home1"}},
		Chats:   []chat.Chat{{ID: "c4", Workspace: "dw1", Placement: node.Placement{ParentID: "dw1", Order: 8}}},
	}
}

func foldersWorkspaces(
	corpus FoldersCorpus,
	managed string,
) []workspace.Workspace {
	live := corpus.Live
	return []workspace.Workspace{
		{ID: "home1", ProjectID: "p1", Kind: workspace.KindHome},
		{ID: "dw1", RepositoryID: "r1", ProjectID: "p1", RefName: "main", IsDefault: true, Provisioning: workspace.Shared},
		{ID: "w1", RepositoryID: "r1", ProjectID: "p1", RefName: "feat", CheckoutPath: filepath.Join(live, "w1"), Provisioning: workspace.Provisioned},
		{ID: "w2", RepositoryID: "r1", ProjectID: "p1", RefName: "old", CheckoutPath: corpus.Missing, Provisioning: workspace.Provisioned},
		{ID: "w3", RepositoryID: "r1", ProjectID: "p1", RefName: "release", Status: workspace.StatusLocked, HeldByPath: "/code/p1/main", Provisioning: workspace.Placeholder},
		{ID: "w4", RepositoryID: "r1", ProjectID: "p1", RefName: "hotfix", HeldByPath: "/code/p1/main", Provisioning: workspace.Placeholder},
		{ID: "w5", RepositoryID: "r1", ProjectID: "p1", RefName: "stable", Status: workspace.StatusLocked, HeldByPath: "/elsewhere/checkout", Provisioning: workspace.Placeholder},
		{ID: "w6", RepositoryID: "r1", ProjectID: "p1", RefName: "managed", HeldByPath: managed, Provisioning: workspace.Placeholder},
		{ID: "w7", RepositoryID: "r1", ProjectID: "p1", RefName: "lts", Status: workspace.StatusLocked, Provisioning: workspace.Placeholder},
		{ID: "w8", RepositoryID: "r1", ProjectID: "p1", RefName: "nested", CheckoutPath: filepath.Join(live, "w8"), Provisioning: workspace.Provisioned},
		{ID: "w9", RepositoryID: "r1", ProjectID: "p1", RefName: "dead", Status: workspace.StatusDeleted, Provisioning: workspace.Provisioned},
		{ID: "w11", RepositoryID: "r1", ProjectID: "p1", RefName: "orphaned", CheckoutPath: filepath.Join(live, "w11"), Provisioning: workspace.Provisioned},
		{ID: "dw2", RepositoryID: "r2", ProjectID: "p1", RefName: "main", IsDefault: true, Provisioning: workspace.Shared},
		{ID: "w10", RepositoryID: "r2", ProjectID: "p1", RefName: "side", CheckoutPath: filepath.Join(live, "w10"), Provisioning: workspace.Provisioned},
	}
}

func foldersNodes() []node.Node {
	return []node.Node{
		{ID: "home1", Kind: node.KindWorkspace},
		{ID: "f1", Kind: node.KindFolder, Order: 0},
		{ID: "r1", Kind: node.KindRepo, ParentID: "f1", Order: 3},
		{ID: "r2", Kind: node.KindRepo, Order: 1},
		{ID: "r3", Kind: node.KindRepo, Order: 4},
		{ID: "dw1", Kind: node.KindWorkspace, ParentID: "r1", Order: 0},
		{ID: "w1", Kind: node.KindWorkspace, ParentID: "dw1", Order: 1},
		{ID: "w2", Kind: node.KindWorkspace, ParentID: "r1", Order: 2},
		{ID: "w3", Kind: node.KindWorkspace, ParentID: "r1", Order: 3},
		{ID: "w4", Kind: node.KindWorkspace, ParentID: "r1", Order: 4},
		{ID: "w5", Kind: node.KindWorkspace, ParentID: "r1", Order: 5},
		{ID: "w6", Kind: node.KindWorkspace, ParentID: "r1", Order: 6},
		{ID: "w7", Kind: node.KindWorkspace, ParentID: "r1", Order: 7},
		{ID: "c4", Kind: node.KindChat, ParentID: "dw1", Order: 8},
		{ID: "w8", Kind: node.KindWorkspace, ParentID: "c4", Order: 0},
		{ID: "w9", Kind: node.KindWorkspace, ParentID: "r1", Order: 9},
		{ID: "w11", Kind: node.KindWorkspace, ParentID: "ghost", Order: 10},
		{ID: "dw2", Kind: node.KindWorkspace, ParentID: "r2", Order: 0},
		{ID: "w10", Kind: node.KindWorkspace, ParentID: "dw2", Order: 1},
	}
}

func foldersChats() []chat.Record {
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return []chat.Record{
		{ID: "c1", WorkspaceRef: "dw1", IsWorkspaceOwner: true, CreatedAt: first},
		{ID: "c2", WorkspaceRef: "w1", IsWorkspaceOwner: true, CreatedAt: first},
		{ID: "c3a", WorkspaceRef: "w3", Type: "chat", CreatedAt: first},
		{ID: "c3", WorkspaceRef: "w3", Type: chat.TypeLead, CreatedAt: first.Add(time.Hour)},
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
