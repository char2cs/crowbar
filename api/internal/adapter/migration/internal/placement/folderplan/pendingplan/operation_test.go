package pendingplan_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/pendingplan/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPendingImpl_KeysEveryOperationToItsSourceRow(t *testing.T) {
	first := WritePending(t, testutil.FixtureHome(t))
	second := WritePending(t, testutil.FixtureHome(t))

	assert.Equal(t, first.Operations, second.Operations)
	for id := range first.Operations {
		_, err := uuid.Parse(id)
		require.NoError(t, err)
	}
}

func TestPendingImpl_LeavesTheOperationsOpenForTheBootResume(t *testing.T) {
	written := WritePending(t, testutil.FixtureHome(t))

	for _, op := range written.Operations {
		assert.Equal(t, operation.Lapsed, op.State, op.Label)
		assert.True(t, op.State.Retryable(), op.Label)
		assert.False(t, op.Dismissed, op.Label)
		assert.Equal(t, FixedClock{}.Now(), op.CreatedAt, op.Label)
	}
}

type FixedClock struct{}

func (FixedClock) Now() time.Time {
	return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
}

var ErrOperationRefused = errors.New("destination refused the operation")

func NewRecordedPending() *recordedPending {
	return &recordedPending{RecordedFolders: folderfix.NewRecordedFolders(), Operations: map[string]operation.Operation{}}
}

func PendingLegacyHome(
	live string,
) snapshot.Home {
	return snapshot.Home{
		Projects: []legacy.Project{
			{ID: "p1", Name: "Alpha", Path: "/code/p1", Deleting: true},
			{ID: "p2", Name: "Beta", Path: "/code/p2"},
		},
		Repos: []legacy.Repository{
			{ID: "r1", ProjectID: "p2", Name: "app", Path: "/code/p2/app", Deleting: true},
			{ID: "r2", ProjectID: "p2", Name: "lib", Path: "/code/p2/lib"},
		},
		Workspaces: []legacy.Workspace{
			{ID: "t1", RepositoryID: "r2", ProjectID: "p2", RefName: "gone", Status: legacy.StatusDeleted, CheckoutPath: filepath.Join(live, "t1"), Provisioning: legacy.Provisioned},
			{ID: "t2", RepositoryID: "r2", ProjectID: "p2", RefName: "shared", Status: legacy.StatusDeleted, Provisioning: legacy.Placeholder},
			{ID: "t3", RepositoryID: "r2", ProjectID: "p2", RefName: "bare", Status: legacy.StatusDeleted, Provisioning: legacy.Provisioned},
			{ID: "t4", RepositoryID: "r2", ProjectID: "p2", RefName: "stray", Status: legacy.StatusDeleted, Provisioning: legacy.Provisioned},
			{ID: "w1", RepositoryID: "r2", ProjectID: "p2", RefName: "feat", CheckoutPath: filepath.Join(live, "w1"), Provisioning: legacy.Provisioned},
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

func RunPending(
	t *testing.T,
	h home.Home,
	facts snapshot.Home,
	destination pending.Destination,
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
	impls[catalog.Folders] = pending.Impl(
		spacefix.SnapshotSource{Home: facts},
		folderfix.RecordedChats{},
		destination,
		FixedClock{},
	)
	return fixture.RunAll(context.Background(), sess, impls)
}

func WritePending(
	t *testing.T,
	h home.Home,
) *recordedPending {
	t.Helper()
	written := NewRecordedPending()
	require.NoError(t, RunPending(t, h, PendingLegacyHome(t.TempDir()), written))
	return written
}

func OperationOn(
	written *recordedPending,
	space string,
	folder string,
) (
	op operation.Operation,
	found bool,
) {
	for _, candidate := range written.Operations {
		if candidate.Space == space && candidate.Folder == folder {
			return candidate, true
		}
	}
	return operation.Operation{}, false
}

type recordedPending struct {
	*folderfix.RecordedFolders
	Operations map[string]operation.Operation
	FailOnce   bool
}

func (r *recordedPending) Open(
	context.Context,
	home.Home,
) (
	pending.Session,
	error,
) {
	return r, nil
}

func (r *recordedPending) PutOperation(
	_ context.Context,
	op operation.Operation,
) error {
	if r.FailOnce {
		r.FailOnce = false
		return ErrOperationRefused
	}
	r.Puts = append(r.Puts, "operation:"+op.ID)
	r.Operations[op.ID] = op
	return nil
}
