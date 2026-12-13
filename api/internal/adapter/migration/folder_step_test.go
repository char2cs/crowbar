package migration_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errFolderRefused = errors.New("destination refused the folder")

type recordedFolders struct {
	folders     map[string]folder.Folder
	puts        []string
	allocations map[string]string
	icons       map[string][]byte
	threads     map[domain.ThreadID]migration.FolderThread
	failAt      string
	failOnce    bool
	failMint    bool
}

func newRecordedFolders() *recordedFolders {
	return &recordedFolders{
		folders:     map[string]folder.Folder{},
		allocations: map[string]string{},
		icons:       map[string][]byte{},
		threads:     map[domain.ThreadID]migration.FolderThread{},
	}
}

func (r *recordedFolders) Open(
	context.Context,
	home.Home,
) (
	migration.FolderSession,
	error,
) {
	return r, nil
}

func (r *recordedFolders) PutFolder(
	_ context.Context,
	write migration.FolderWrite,
) error {
	f := write.Folder
	if r.failOnce && r.failAt == f.ID {
		r.failOnce = false
		return errFolderRefused
	}
	if write.Allocation != "" {
		r.puts = append(r.puts, "allocation:"+write.Allocation)
		r.allocations[write.Allocation] = f.Space + "/" + f.Owner().String()
	}
	r.puts = append(r.puts, "folder:"+f.ID)
	r.folders[f.ID] = f
	if len(write.Image) > 0 {
		r.puts = append(r.puts, "icon:"+f.ID)
		r.icons[f.ID] = write.Image
	}
	return nil
}

func (r *recordedFolders) MintThread(
	_ context.Context,
	thread migration.FolderThread,
) error {
	if r.failMint {
		r.failMint = false
		return errFolderRefused
	}
	r.puts = append(r.puts, "thread:"+thread.ID.String())
	r.threads[thread.ID] = thread
	return nil
}

func (r *recordedFolders) Close() error {
	return nil
}

type recordedChats struct {
	chats []domain.Chat
	err   error
}

func (c recordedChats) Chats(
	context.Context,
	home.Home,
) (
	[]domain.Chat,
	error,
) {
	return c.chats, c.err
}

func runFolders(
	t *testing.T,
	h home.Home,
	legacy migration.LegacyHome,
	chats recordedChats,
	destination migration.FolderDestination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = migrate.Impl{Apply: skipStep}
	}
	impls[migration.StepFolders] = migration.FoldersImpl(snapshotSource{home: legacy}, chats, destination)
	return migration.RunAll(context.Background(), sess, impls)
}

type foldersCorpus struct {
	home    migration.LegacyHome
	chats   recordedChats
	live    string
	missing string
	icon    []byte
}

func newFoldersCorpus(
	t *testing.T,
	h home.Home,
) (
	corpus foldersCorpus,
) {
	t.Helper()
	live := t.TempDir()
	corpus = foldersCorpus{live: live, missing: filepath.Join(live, "gone"), icon: []byte("png-bytes")}
	for _, name := range []string{"w1", "w8", "w10", "w11"} {
		require.NoError(t, os.MkdirAll(filepath.Join(live, name), 0o700))
	}
	iconPath := filepath.Join(h.Root(), "projects", "p1", "r3", "icon")
	require.NoError(t, os.MkdirAll(filepath.Dir(iconPath), 0o700))
	require.NoError(t, os.WriteFile(iconPath, corpus.icon, 0o600))
	managed := filepath.Join(h.Root(), "projects", "p1", "r1", "x", "worktree")
	corpus.home = foldersLegacyHome(corpus, managed)
	corpus.chats = recordedChats{chats: foldersChats()}
	return corpus
}

func foldersLegacyHome(
	corpus foldersCorpus,
	managed string,
) migration.LegacyHome {
	live := corpus.live
	return migration.LegacyHome{
		Projects: []domain.Project{{ID: "p1", Name: "Alpha", Path: "/code/p1"}},
		Workspaces: []domain.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: domain.WorkspaceKindHome},
			{ID: "dw1", RepoID: "r1", ProjectID: "p1", Branch: "main", IsDefault: true, Provisioning: domain.WorkspaceShared},
			{ID: "w1", RepoID: "r1", ProjectID: "p1", Branch: "feat", WorktreePath: filepath.Join(live, "w1"), Provisioning: domain.WorkspaceProvisioned},
			{ID: "w2", RepoID: "r1", ProjectID: "p1", Branch: "old", WorktreePath: corpus.missing, Provisioning: domain.WorkspaceProvisioned},
			{ID: "w3", RepoID: "r1", ProjectID: "p1", Branch: "release", Status: domain.WorkspaceStatusLocked, HeldByPath: "/code/p1/main", Provisioning: domain.WorkspacePlaceholder},
			{ID: "w4", RepoID: "r1", ProjectID: "p1", Branch: "hotfix", HeldByPath: "/code/p1/main", Provisioning: domain.WorkspacePlaceholder},
			{ID: "w5", RepoID: "r1", ProjectID: "p1", Branch: "stable", Status: domain.WorkspaceStatusLocked, HeldByPath: "/elsewhere/checkout", Provisioning: domain.WorkspacePlaceholder},
			{ID: "w6", RepoID: "r1", ProjectID: "p1", Branch: "managed", HeldByPath: managed, Provisioning: domain.WorkspacePlaceholder},
			{ID: "w7", RepoID: "r1", ProjectID: "p1", Branch: "lts", Status: domain.WorkspaceStatusLocked, Provisioning: domain.WorkspacePlaceholder},
			{ID: "w8", RepoID: "r1", ProjectID: "p1", Branch: "nested", WorktreePath: filepath.Join(live, "w8"), Provisioning: domain.WorkspaceProvisioned},
			{ID: "w9", RepoID: "r1", ProjectID: "p1", Branch: "dead", Status: domain.WorkspaceStatusDeleted, Provisioning: domain.WorkspaceProvisioned},
			{ID: "w11", RepoID: "r1", ProjectID: "p1", Branch: "orphaned", WorktreePath: filepath.Join(live, "w11"), Provisioning: domain.WorkspaceProvisioned},
			{ID: "dw2", RepoID: "r2", ProjectID: "p1", Branch: "main", IsDefault: true, Provisioning: domain.WorkspaceShared},
			{ID: "w10", RepoID: "r2", ProjectID: "p1", Branch: "side", WorktreePath: filepath.Join(live, "w10"), Provisioning: domain.WorkspaceProvisioned},
		},
		Repos: []domain.Repository{
			{ID: "r1", ProjectID: "p1", Name: "app", Path: "/code/p1/app", AvatarEmoji: "🧪"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
			{ID: "r3", ProjectID: "p1", Name: "lib", Path: "/code/p1/lib", AvatarHasIcon: true},
		},
		Nodes: []tree.Node{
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
		},
		Folders: []tree.Folder{{ID: "f1", Name: "Docs", HomeID: "home1"}},
		Chats:   []migration.LegacyChat{{ID: "c4", Workspace: "dw1", Placement: tree.Placement{ParentID: "dw1", Order: 8}}},
	}
}

func foldersChats() []domain.Chat {
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return []domain.Chat{
		{ID: "c1", WorkspaceID: "dw1", OwnsWorkspace: true, CreatedAt: first},
		{ID: "c2", WorkspaceID: "w1", OwnsWorkspace: true, CreatedAt: first},
		{ID: "c3a", WorkspaceID: "w3", Type: domain.ChatTypeChat, CreatedAt: first},
		{ID: "c3", WorkspaceID: "w3", Type: domain.ChatTypeBranch, CreatedAt: first.Add(time.Hour)},
		{ID: "c4", WorkspaceID: "dw1", CreatedAt: first},
	}
}

func writeFolders(
	t *testing.T,
	h home.Home,
	corpus foldersCorpus,
) *recordedFolders {
	t.Helper()
	written := newRecordedFolders()
	require.NoError(t, runFolders(t, h, corpus.home, corpus.chats, written))
	return written
}

func TestFoldersImpl_WritesEveryRepoAndWorkspaceAsAGitFolder(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := writeFolders(t, h, newFoldersCorpus(t, h))

	for _, id := range []string{"r1", "r2", "r3", "w1", "w2", "w3", "w4", "w5", "w6", "w7", "w8", "w10", "w11"} {
		got, ok := written.folders[id]
		require.True(t, ok, id)
		assert.Equal(t, "git", got.Owner().String(), id)
	}
	for _, id := range []string{"dw1", "dw2", "home1", "w9"} {
		assert.NotContains(t, written.folders, id)
	}
	assert.Len(t, written.folders, 13)
}

func TestFoldersImpl_CountsWhatItWrote(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeFolders(t, h, newFoldersCorpus(t, h))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, migrate.Counts{
		"repo_folders":        3,
		"worktree_folders":    5,
		"placeholder_folders": 5,
		"detached_folders":    1,
		"flattened":           1,
		"minted_threads":      9,
		"allocations":         5,
		"rehung":              1,
	}, report.Last.Counts)
}

func TestFoldersImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newFoldersCorpus(t, h)
	written := newRecordedFolders()
	written.failAt, written.failOnce = "w3", true

	err := runFolders(t, h, corpus.home, corpus.chats, written)
	var halt *migrate.Halt
	require.ErrorAs(t, err, &halt)
	first := len(written.puts)

	require.NoError(t, runFolders(t, h, corpus.home, corpus.chats, written))

	seen := map[string]int{}
	for _, put := range written.puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
	assert.Greater(t, len(written.puts), first)
	assert.Contains(t, written.folders, "w3")
}

func TestFoldersImpl_ReportsWhatCannotBeRead(t *testing.T) {
	errChats := errors.New("ledger unreadable")
	tests := []struct {
		name  string
		chats func(foldersCorpus) recordedChats
	}{
		{"a chat source that fails halts the step", func(foldersCorpus) recordedChats { return recordedChats{err: errChats} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			corpus := newFoldersCorpus(t, h)
			written := newRecordedFolders()

			err := runFolders(t, h, corpus.home, tt.chats(corpus), written)

			var halt *migrate.Halt
			require.ErrorAs(t, err, &halt)
			require.ErrorContains(t, err, errChats.Error())
			assert.Empty(t, written.puts)
		})
	}
}

func TestFoldersImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newFoldersCorpus(t, h)
	written := newRecordedFolders()
	sess, err := migration.Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	impl := migration.FoldersImpl(snapshotSource{home: corpus.home}, corpus.chats, written)
	counts, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.puts)
}

func TestFoldersImpl_ARerunAfterAFailureBetweenAFolderAndItsThreadWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newFoldersCorpus(t, h)
	written := newRecordedFolders()
	written.failMint = true

	var halt *migrate.Halt
	require.ErrorAs(t, runFolders(t, h, corpus.home, corpus.chats, written), &halt)

	require.NoError(t, runFolders(t, h, corpus.home, corpus.chats, written))

	seen := map[string]int{}
	for _, put := range written.puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
}
