package pendingfix

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var ErrOperationRefused = errors.New("destination refused the operation")

func NewRecordedPending() *recordedPending {
	return &recordedPending{RecordedFolders: folderfix.NewRecordedFolders(), Operations: map[string]operation.Operation{}}
}

func PendingLegacyHome(
	live string,
) snapshot.Home {
	return snapshot.Home{
		Projects: []workspace.Project{
			{ID: "p1", Name: "Alpha", Path: "/code/p1", Deleting: true},
			{ID: "p2", Name: "Beta", Path: "/code/p2"},
		},
		Repos: []workspace.Repository{
			{ID: "r1", ProjectID: "p2", Name: "app", Path: "/code/p2/app", Deleting: true},
			{ID: "r2", ProjectID: "p2", Name: "lib", Path: "/code/p2/lib"},
		},
		Workspaces: []workspace.Workspace{
			{ID: "t1", RepositoryID: "r2", ProjectID: "p2", RefName: "gone", Status: workspace.StatusDeleted, CheckoutPath: filepath.Join(live, "t1"), Provisioning: workspace.Provisioned},
			{ID: "t2", RepositoryID: "r2", ProjectID: "p2", RefName: "shared", Status: workspace.StatusDeleted, Provisioning: workspace.Placeholder},
			{ID: "t3", RepositoryID: "r2", ProjectID: "p2", RefName: "bare", Status: workspace.StatusDeleted, Provisioning: workspace.Provisioned},
			{ID: "t4", RepositoryID: "r2", ProjectID: "p2", RefName: "stray", Status: workspace.StatusDeleted, Provisioning: workspace.Provisioned},
			{ID: "w1", RepositoryID: "r2", ProjectID: "p2", RefName: "feat", CheckoutPath: filepath.Join(live, "w1"), Provisioning: workspace.Provisioned},
		},
		Nodes: []node.Node{
			{ID: "r1", Kind: node.KindRepo, Order: 0},
			{ID: "r2", Kind: node.KindRepo, Order: 1},
			{ID: "t1", Kind: node.KindWorkspace, ParentID: "r2", Order: 0},
			{ID: "t2", Kind: node.KindWorkspace, ParentID: "r2", Order: 1},
			{ID: "t3", Kind: node.KindWorkspace, ParentID: "r2", Order: 2},
			{ID: "w1", Kind: node.KindWorkspace, ParentID: "r2", Order: 3},
			{ID: "t4", Kind: node.KindWorkspace, ParentID: "ghost", Order: 4},
		},
	}
}

func RunPending(
	t *testing.T,
	h home.Home,
	legacy snapshot.Home,
	destination pending.Destination,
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
	impls[step.Folders] = pending.Impl(
		spacefix.SnapshotSource{Home: legacy},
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
