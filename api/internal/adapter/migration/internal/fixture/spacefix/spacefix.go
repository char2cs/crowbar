package spacefix

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	spacepkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errPutRefused = errors.New("destination refused the write")

func NewRecordedSpaces() *recordedSpaces {
	return &recordedSpaces{Spaces: map[string]space.Space{}, Folders: map[string]folder.Folder{}}
}

func RunSpaces(
	t *testing.T,
	h home.Home,
	source SnapshotSource,
	destination spacepkg.Destination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, setting.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = apply.Impl{Apply: SkipStep}
	}
	impls[step.Spaces] = spacepkg.Impl(source, destination)
	return fixture.RunAll(context.Background(), sess, impls)
}

func SpacesHome() snapshot.Home {
	return snapshot.Home{
		Projects: []workspace.Project{
			{ID: "p1", Name: "Alpha", Path: "/code/p1", Order: 0, AvatarEmoji: "🚀"},
			{ID: "p2", Name: "Beta", Path: "/code/p2", Order: 1, AvatarHasIcon: true, AvatarVersion: 3},
		},
		Workspaces: []workspace.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: workspace.KindHome},
			{ID: "home2", ProjectID: "p2", Kind: workspace.KindHome},
		},
		Repos: []workspace.Repository{
			{ID: "r1", ProjectID: "p1", Name: "inside", Path: "/code/p1/inside"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
		},
		Nodes: []node.Node{
			{ID: "r1", Kind: node.KindRepo, ParentID: "f1", Order: 0},
			{ID: "r2", Kind: node.KindRepo, Order: 1},
			{ID: "f1", Kind: node.KindFolder, Order: 4},
			{ID: "f2", Kind: node.KindFolder, ParentID: "f1", Order: 2},
			{ID: "f3", Kind: node.KindFolder, ParentID: "r2", Order: 0},
			{ID: "f4", Kind: node.KindFolder, ParentID: "gone", Order: 7},
			{ID: "w1", Kind: node.Kind("whiteboard"), ParentID: "f1", Name: "Board", Order: 3},
		},
		Folders: []node.Folder{
			{ID: "f1", Name: "Docs", HomeID: "home1"},
			{ID: "f2", Name: "Specs", HomeID: "home1"},
			{ID: "f3", Name: "Notes", RepositoryID: "r2"},
			{ID: "f4", Name: "Strays", HomeID: "home2"},
		},
	}
}

func SkipStep(
	context.Context,
	migratestep.Env,
	*savepoint.Checkpoints,
) (
	tally.Counts,
	error,
) {
	return nil, nil
}
