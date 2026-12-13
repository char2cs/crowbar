package migration_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errOperationRefused = errors.New("destination refused the operation")

type fixedClock struct{}

func (fixedClock) Now() time.Time {
	return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
}

type recordedPending struct {
	*recordedFolders
	operations map[string]operation.Operation
	failOnce   bool
}

func newRecordedPending() *recordedPending {
	return &recordedPending{recordedFolders: newRecordedFolders(), operations: map[string]operation.Operation{}}
}

func (r *recordedPending) Open(
	context.Context,
	home.Home,
) (
	migration.PendingSession,
	error,
) {
	return r, nil
}

func (r *recordedPending) PutOperation(
	_ context.Context,
	op operation.Operation,
) error {
	if r.failOnce {
		r.failOnce = false
		return errOperationRefused
	}
	r.puts = append(r.puts, "operation:"+op.ID)
	r.operations[op.ID] = op
	return nil
}

func pendingLegacyHome(
	live string,
) migration.LegacyHome {
	return migration.LegacyHome{
		Projects: []domain.Project{
			{ID: "p1", Name: "Alpha", Path: "/code/p1", Deleting: true},
			{ID: "p2", Name: "Beta", Path: "/code/p2"},
		},
		Repos: []domain.Repository{
			{ID: "r1", ProjectID: "p2", Name: "app", Path: "/code/p2/app", Deleting: true},
			{ID: "r2", ProjectID: "p2", Name: "lib", Path: "/code/p2/lib"},
		},
		Workspaces: []domain.Workspace{
			{ID: "t1", RepoID: "r2", ProjectID: "p2", Branch: "gone", Status: domain.WorkspaceStatusDeleted, WorktreePath: filepath.Join(live, "t1"), Provisioning: domain.WorkspaceProvisioned},
			{ID: "t2", RepoID: "r2", ProjectID: "p2", Branch: "shared", Status: domain.WorkspaceStatusDeleted, Provisioning: domain.WorkspacePlaceholder},
			{ID: "t3", RepoID: "r2", ProjectID: "p2", Branch: "bare", Status: domain.WorkspaceStatusDeleted, Provisioning: domain.WorkspaceProvisioned},
			{ID: "t4", RepoID: "r2", ProjectID: "p2", Branch: "stray", Status: domain.WorkspaceStatusDeleted, Provisioning: domain.WorkspaceProvisioned},
			{ID: "w1", RepoID: "r2", ProjectID: "p2", Branch: "feat", WorktreePath: filepath.Join(live, "w1"), Provisioning: domain.WorkspaceProvisioned},
		},
		Nodes: []tree.Node{
			{ID: "r1", Kind: tree.KindRepo, Order: 0},
			{ID: "r2", Kind: tree.KindRepo, Order: 1},
			{ID: "t1", Kind: tree.KindWorkspace, ParentID: "r2", Order: 0},
			{ID: "t2", Kind: tree.KindWorkspace, ParentID: "r2", Order: 1},
			{ID: "t3", Kind: tree.KindWorkspace, ParentID: "r2", Order: 2},
			{ID: "w1", Kind: tree.KindWorkspace, ParentID: "r2", Order: 3},
			{ID: "t4", Kind: tree.KindWorkspace, ParentID: "ghost", Order: 4},
		},
	}
}

func runPending(
	t *testing.T,
	h home.Home,
	legacy migration.LegacyHome,
	destination migration.PendingDestination,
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
	impls[migration.StepFolders] = migration.PendingImpl(
		snapshotSource{home: legacy},
		recordedChats{},
		destination,
		fixedClock{},
	)
	return migration.RunAll(context.Background(), sess, impls)
}

func writePending(
	t *testing.T,
	h home.Home,
) *recordedPending {
	t.Helper()
	written := newRecordedPending()
	require.NoError(t, runPending(t, h, pendingLegacyHome(t.TempDir()), written))
	return written
}

func operationOn(
	written *recordedPending,
	space string,
	folder string,
) (
	op operation.Operation,
	found bool,
) {
	for _, candidate := range written.operations {
		if candidate.Space == space && candidate.Folder == folder {
			return candidate, true
		}
	}
	return operation.Operation{}, false
}

func TestPendingImpl_CountsWhatItCarried(t *testing.T) {
	h := testutil.FixtureHome(t)
	writePending(t, h)

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, int64(1), report.Last.Counts["deleting_projects"])
	assert.Equal(t, int64(1), report.Last.Counts["deleting_repos"])
	assert.Equal(t, int64(4), report.Last.Counts["tombstones"])
	assert.Equal(t, int64(1), report.Last.Counts["rehung"])
	assert.Equal(t, int64(1), report.Last.Counts["discards"])
}

func TestPendingImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	legacy := pendingLegacyHome(t.TempDir())
	written := newRecordedPending()
	written.failOnce = true

	err := runPending(t, h, legacy, written)
	var halt *migrate.Halt
	require.ErrorAs(t, err, &halt)
	require.ErrorContains(t, err, errOperationRefused.Error())

	require.NoError(t, runPending(t, h, legacy, written))

	seen := map[string]int{}
	for _, put := range written.puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
	assert.Len(t, written.operations, 3)
}

func TestPendingImpl_ReportsWhatCannotBeRead(t *testing.T) {
	errChats := errors.New("ledger unreadable")
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "rows")
	written := newRecordedPending()
	impl := migration.PendingImpl(
		snapshotSource{home: pendingLegacyHome(t.TempDir())},
		recordedChats{err: errChats},
		written,
		fixedClock{},
	)

	_, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

	require.ErrorIs(t, err, errChats)
	assert.Empty(t, written.puts)
}

func TestPendingImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := newRecordedPending()
	impl := migration.PendingImpl(
		snapshotSource{home: pendingLegacyHome(t.TempDir())},
		recordedChats{},
		written,
		fixedClock{},
	)

	counts, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.puts)
}
