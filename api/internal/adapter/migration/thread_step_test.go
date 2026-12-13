package migration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errThreadRefused = errors.New("destination refused the thread")

type recordedThreads struct {
	threads  map[domain.ThreadID]ThreadWrite
	puts     []string
	failAt   domain.ThreadID
	failOnce bool
	closed   int
}

func newRecordedThreads() *recordedThreads {
	return &recordedThreads{threads: map[domain.ThreadID]ThreadWrite{}}
}

func (r *recordedThreads) Open(
	context.Context,
	home.Home,
) (
	ThreadSession,
	error,
) {
	return r, nil
}

func (r *recordedThreads) PutThread(
	_ context.Context,
	write ThreadWrite,
) error {
	id := write.Record.ID
	if r.failOnce && r.failAt == id {
		r.failOnce = false
		return errThreadRefused
	}
	r.puts = append(r.puts, id.String())
	r.threads[id] = write
	return nil
}

func (r *recordedThreads) Close() error {
	r.closed++
	return nil
}

func runThreads(
	t *testing.T,
	h home.Home,
	legacy LegacyHome,
	chats recordedChats,
	destination ThreadDestination,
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
	impls[StepThreads] = ThreadsImpl(snapshotSource{home: legacy}, chats, destination)
	return RunAll(context.Background(), sess, impls)
}

func newThreadsCorpus(
	t *testing.T,
	h home.Home,
) (
	corpus foldersCorpus,
) {
	t.Helper()
	corpus = newFoldersCorpus(t, h)
	first := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	corpus.home.Chats = []LegacyChat{
		{ID: "c1", Workspace: "dw1", Placement: tree.Placement{ParentID: "dw1", Order: 0}},
		{ID: "c2", Workspace: "w1", Placement: tree.Placement{ParentID: "w1", Order: 0}},
		{ID: "c3", Workspace: "w3", Placement: tree.Placement{ParentID: "w3", Order: 2}},
		{ID: "c4", Workspace: "dw1", Placement: tree.Placement{ParentID: "gone", Order: 8}},
		{ID: "c5", Workspace: "w1", Placement: tree.Placement{ParentID: "c2", Order: 1}},
		{ID: "c6", Workspace: "w1", Placement: tree.Placement{ParentID: "c5", Order: 0}},
		{ID: "c7", Workspace: "home1", Placement: tree.Placement{ParentID: "home1", Order: 3}},
		{ID: "c8", Workspace: "w9", Placement: tree.Placement{ParentID: "w9", Order: 0}},
		{ID: "c9", Workspace: "dw2", Placement: tree.Placement{ParentID: "dw2", Order: 5}},
		{ID: "c10", Workspace: "w10", Placement: tree.Placement{ParentID: "w10", Order: 1}},
		{ID: "c11", Workspace: "dw1", Placement: tree.Placement{ParentID: "f1", Order: 6}},
		{ID: "c12", Workspace: "w2", Placement: tree.Placement{ParentID: "r1", Order: 4}},
	}
	corpus.chats = recordedChats{chats: []legacyChatRecord{
		{ID: "c1", WorkspaceRef: "dw1", IsWorkspaceOwner: true, Title: "Main", TitleLocked: true, CreatedAt: first, Model: "m1", Effort: "high", PermissionLevel: "plan", PermissionLevelExplicit: true, Surface: "chat", ProviderID: "claude", Type: legacyChatTypeLead, RepositoryID: "r1"},
		{ID: "c2", WorkspaceRef: "w1", IsWorkspaceOwner: true, CreatedAt: first},
		{ID: "c3", WorkspaceRef: "w3", CreatedAt: first},
		{ID: "c4", WorkspaceRef: "dw1", CreatedAt: first},
		{ID: "c5", WorkspaceRef: "w1", CreatedAt: first, Surface: "terminal"},
		{ID: "c6", WorkspaceRef: "w1", CreatedAt: first},
		{ID: "c7", WorkspaceRef: "home1", CreatedAt: first},
		{ID: "c8", WorkspaceRef: "w9", CreatedAt: first},
		{ID: "c9", WorkspaceRef: "dw2", CreatedAt: first},
		{ID: "c10", WorkspaceRef: "w10", CreatedAt: first},
		{ID: "c11", WorkspaceRef: "dw1", CreatedAt: first},
		{ID: "c12", WorkspaceRef: "w2", CreatedAt: first},
		{ID: "c13", WorkspaceRef: "dw1", CreatedAt: first},
	}}
	return corpus
}

func writeThreads(
	t *testing.T,
	h home.Home,
	corpus foldersCorpus,
) *recordedThreads {
	t.Helper()
	written := newRecordedThreads()
	require.NoError(t, runThreads(t, h, corpus.home, corpus.chats, written))
	return written
}

func TestThreadsImpl_CountsWhatItWroteAndWhatItSkipped(t *testing.T) {
	h := testutil.FixtureHome(t)
	writeThreads(t, h, newThreadsCorpus(t, h))

	cat, err := Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, Implemented, migrate.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, migrate.Counts{
		"threads":          11,
		"placements":       11,
		"rehung":           1,
		"tombstoned_chats": 1,
		"unplaced_chats":   1,
	}, report.Last.Counts)
}

func TestThreadsImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newThreadsCorpus(t, h)
	written := newRecordedThreads()
	written.failAt, written.failOnce = "c3", true

	err := runThreads(t, h, corpus.home, corpus.chats, written)
	var halt *migrate.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errThreadRefused.Error())
	first := len(written.puts)

	require.NoError(t, runThreads(t, h, corpus.home, corpus.chats, written))

	seen := map[string]int{}
	for _, put := range written.puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
	assert.Greater(t, len(written.puts), first)
	assert.Contains(t, written.threads, domain.ThreadID("c3"))
	assert.Equal(t, 2, written.closed)
}

func TestThreadsImpl_ReportsWhatCannotBeRead(t *testing.T) {
	errChats := errors.New("ledger unreadable")
	h := testutil.FixtureHome(t)
	corpus := newThreadsCorpus(t, h)
	written := newRecordedThreads()

	err := runThreads(t, h, corpus.home, recordedChats{err: errChats}, written)

	var halt *migrate.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errChats.Error())
	assert.Empty(t, written.puts)
}

func TestThreadsImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newThreadsCorpus(t, h)
	written := newRecordedThreads()
	sess, err := Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	impl := ThreadsImpl(snapshotSource{home: corpus.home}, corpus.chats, written)
	counts, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.puts)
}
