package migration

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errFolderRefused = errors.New("destination refused the folder")

type recordedFolders struct {
	folders     map[string]folder.Folder
	puts        []string
	allocations map[string]string
	icons       map[string][]byte
	threads     map[domain.ThreadID]FolderThread
	failAt      string
	failOnce    bool
	failMint    bool
}

func newRecordedFolders() *recordedFolders {
	return &recordedFolders{
		folders:     map[string]folder.Folder{},
		allocations: map[string]string{},
		icons:       map[string][]byte{},
		threads:     map[domain.ThreadID]FolderThread{},
	}
}

func (r *recordedFolders) Open(
	context.Context,
	home.Home,
) (
	FolderSession,
	error,
) {
	return r, nil
}

func (r *recordedFolders) PutFolder(
	_ context.Context,
	write FolderWrite,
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
	thread FolderThread,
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
	chats []legacyChatRecord
	err   error
}

func (c recordedChats) Chats(
	context.Context,
	home.Home,
) (
	[]legacyChatRecord,
	error,
) {
	return c.chats, c.err
}

func runFolders(
	t *testing.T,
	h home.Home,
	legacy LegacyHome,
	chats recordedChats,
	destination FolderDestination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := Impls(ImplArgs{})
	for number := range impls {
		impls[number] = migrate.Impl{Apply: skipStep}
	}
	impls[StepFolders] = FoldersImpl(snapshotSource{home: legacy}, chats, destination)
	return RunAll(context.Background(), sess, impls)
}

type foldersCorpus struct {
	home    LegacyHome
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
) LegacyHome {
	live := corpus.live
	return LegacyHome{
		Projects: []legacyProject{{ID: "p1", Name: "Alpha", Path: "/code/p1"}},
		Workspaces: []legacyWorkspace{
			{ID: "home1", ProjectID: "p1", Kind: legacyKindHome},
			{ID: "dw1", RepositoryID: "r1", ProjectID: "p1", RefName: "main", IsDefault: true, Provisioning: legacyShared},
			{ID: "w1", RepositoryID: "r1", ProjectID: "p1", RefName: "feat", CheckoutPath: filepath.Join(live, "w1"), Provisioning: legacyProvisioned},
			{ID: "w2", RepositoryID: "r1", ProjectID: "p1", RefName: "old", CheckoutPath: corpus.missing, Provisioning: legacyProvisioned},
			{ID: "w3", RepositoryID: "r1", ProjectID: "p1", RefName: "release", Status: legacyStatusLocked, HeldByPath: "/code/p1/main", Provisioning: legacyPlaceholder},
			{ID: "w4", RepositoryID: "r1", ProjectID: "p1", RefName: "hotfix", HeldByPath: "/code/p1/main", Provisioning: legacyPlaceholder},
			{ID: "w5", RepositoryID: "r1", ProjectID: "p1", RefName: "stable", Status: legacyStatusLocked, HeldByPath: "/elsewhere/checkout", Provisioning: legacyPlaceholder},
			{ID: "w6", RepositoryID: "r1", ProjectID: "p1", RefName: "managed", HeldByPath: managed, Provisioning: legacyPlaceholder},
			{ID: "w7", RepositoryID: "r1", ProjectID: "p1", RefName: "lts", Status: legacyStatusLocked, Provisioning: legacyPlaceholder},
			{ID: "w8", RepositoryID: "r1", ProjectID: "p1", RefName: "nested", CheckoutPath: filepath.Join(live, "w8"), Provisioning: legacyProvisioned},
			{ID: "w9", RepositoryID: "r1", ProjectID: "p1", RefName: "dead", Status: legacyStatusDeleted, Provisioning: legacyProvisioned},
			{ID: "w11", RepositoryID: "r1", ProjectID: "p1", RefName: "orphaned", CheckoutPath: filepath.Join(live, "w11"), Provisioning: legacyProvisioned},
			{ID: "dw2", RepositoryID: "r2", ProjectID: "p1", RefName: "main", IsDefault: true, Provisioning: legacyShared},
			{ID: "w10", RepositoryID: "r2", ProjectID: "p1", RefName: "side", CheckoutPath: filepath.Join(live, "w10"), Provisioning: legacyProvisioned},
		},
		Repos: []legacyRepository{
			{ID: "r1", ProjectID: "p1", Name: "app", Path: "/code/p1/app", AvatarEmoji: "🧪"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
			{ID: "r3", ProjectID: "p1", Name: "lib", Path: "/code/p1/lib", AvatarHasIcon: true},
		},
		Nodes: []legacyNode{
			{ID: "home1", Kind: legacyNodeKindWorkspace},
			{ID: "f1", Kind: legacyNodeKindFolder, Order: 0},
			{ID: "r1", Kind: legacyNodeKindRepo, ParentID: "f1", Order: 3},
			{ID: "r2", Kind: legacyNodeKindRepo, Order: 1},
			{ID: "r3", Kind: legacyNodeKindRepo, Order: 4},
			{ID: "dw1", Kind: legacyNodeKindWorkspace, ParentID: "r1", Order: 0},
			{ID: "w1", Kind: legacyNodeKindWorkspace, ParentID: "dw1", Order: 1},
			{ID: "w2", Kind: legacyNodeKindWorkspace, ParentID: "r1", Order: 2},
			{ID: "w3", Kind: legacyNodeKindWorkspace, ParentID: "r1", Order: 3},
			{ID: "w4", Kind: legacyNodeKindWorkspace, ParentID: "r1", Order: 4},
			{ID: "w5", Kind: legacyNodeKindWorkspace, ParentID: "r1", Order: 5},
			{ID: "w6", Kind: legacyNodeKindWorkspace, ParentID: "r1", Order: 6},
			{ID: "w7", Kind: legacyNodeKindWorkspace, ParentID: "r1", Order: 7},
			{ID: "c4", Kind: legacyNodeKindChat, ParentID: "dw1", Order: 8},
			{ID: "w8", Kind: legacyNodeKindWorkspace, ParentID: "c4", Order: 0},
			{ID: "w9", Kind: legacyNodeKindWorkspace, ParentID: "r1", Order: 9},
			{ID: "w11", Kind: legacyNodeKindWorkspace, ParentID: "ghost", Order: 10},
			{ID: "dw2", Kind: legacyNodeKindWorkspace, ParentID: "r2", Order: 0},
			{ID: "w10", Kind: legacyNodeKindWorkspace, ParentID: "dw2", Order: 1},
		},
		Folders: []legacyTreeFolder{{ID: "f1", Name: "Docs", HomeID: "home1"}},
		Chats:   []LegacyChat{{ID: "c4", Workspace: "dw1", Placement: legacyPlacement{ParentID: "dw1", Order: 8}}},
	}
}

func foldersChats() []legacyChatRecord {
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return []legacyChatRecord{
		{ID: "c1", WorkspaceRef: "dw1", IsWorkspaceOwner: true, CreatedAt: first},
		{ID: "c2", WorkspaceRef: "w1", IsWorkspaceOwner: true, CreatedAt: first},
		{ID: "c3a", WorkspaceRef: "w3", Type: "chat", CreatedAt: first},
		{ID: "c3", WorkspaceRef: "w3", Type: legacyChatTypeLead, CreatedAt: first.Add(time.Hour)},
		{ID: "c4", WorkspaceRef: "dw1", CreatedAt: first},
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

	cat, err := Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, Implemented, migrate.Options{})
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
	sess, err := Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	impl := FoldersImpl(snapshotSource{home: corpus.home}, corpus.chats, written)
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

func TestFoldersImpl_WritesUserFoldersBeneathOwnedFoldersAfterTheirParents(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newFoldersCorpus(t, h)
	corpus.home.Nodes = append(corpus.home.Nodes,
		legacyNode{ID: "u1", Kind: legacyNodeKindFolder, ParentID: "r1", Order: 20},
		legacyNode{ID: "u2", Kind: legacyNodeKindFolder, ParentID: "w1", Order: 0},
		legacyNode{ID: "u3", Kind: legacyNodeKindFolder, ParentID: "u1", Order: 0},
	)
	corpus.home.Folders = append(corpus.home.Folders,
		legacyTreeFolder{ID: "u1", Name: "Under repo", HomeID: "home1"},
		legacyTreeFolder{ID: "u2", Name: "Under worktree", HomeID: "home1"},
		legacyTreeFolder{ID: "u3", Name: "Under that", HomeID: "home1"},
	)
	written := newRecordedFolders()
	written.failAt, written.failOnce = "u3", true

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
	for id, f := range written.folders {
		if f.Parent != "" && f.Parent != "f1" {
			require.Contains(t, written.folders, f.Parent, id)
			assert.Less(t, slices.Index(written.puts, "folder:"+f.Parent), slices.Index(written.puts, "folder:"+id), id)
		}
	}
	for _, id := range []string{"u1", "u2", "u3"} {
		assert.True(t, written.folders[id].Owner().IsUser(), id)
	}
	assert.Equal(t, "r1", written.folders["u1"].Parent)
	assert.Equal(t, "w1", written.folders["u2"].Parent)
	assert.Equal(t, "u1", written.folders["u3"].Parent)
	assert.Equal(t, "f1", written.folders["r1"].Parent)
}
