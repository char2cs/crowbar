package space_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/space"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestSpacesImpl_CountsWhatItWrote(t *testing.T) {
	h := testutil.FixtureHome(t)

	require.NoError(t, RunSpaces(t, h, spacecorpus.SnapshotSource{Home: spacecorpus.SpacesHome()}, spacecorpus.NewRecordedSpaces()))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, apply.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, migratetally.Counts{
		"spaces":         3,
		"rehung":         1,
		"repo_spaces":    1,
		"user_folders":   4,
		"unknown_shapes": 1,
	}, report.Last.Counts)
}

func TestSpacesImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := spacecorpus.NewRecordedSpaces()
	written.FailAt, written.FailOnce = "f2", true

	err := RunSpaces(t, h, spacecorpus.SnapshotSource{Home: spacecorpus.SpacesHome()}, written)
	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	first := len(written.Puts)

	err = RunSpaces(t, h, spacecorpus.SnapshotSource{Home: spacecorpus.SpacesHome()}, written)
	require.NoError(t, err)

	seen := map[string]int{}
	for _, put := range written.Puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
	assert.Greater(t, len(written.Puts), first)
	assert.Contains(t, written.Folders, "f2")
}

func TestSpacesImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := spacecorpus.NewRecordedSpaces()
	sess, err := migration.Begin(context.Background(), h, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	impl := space.Impl(spacecorpus.SnapshotSource{Home: spacecorpus.SpacesHome()}, written)
	counts, err := impl.Apply(context.Background(), migratestep.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.Puts)
}

func TestSpacesImpl_LeavesFoldersBeneathOwnedFoldersToTheFoldersStep(t *testing.T) {
	old := spacecorpus.SpacesHome()
	old.Workspaces = append(old.Workspaces,
		legacy.Workspace{ID: "wk1", RepositoryID: "r1", ProjectID: "p1", RefName: "feat", CheckoutPath: "/code/p1/w1", Provisioning: legacy.Provisioned},
	)
	old.Nodes = append(old.Nodes,
		tree.Node{ID: "wk1", Kind: tree.KindWorkspace, ParentID: "r1", Order: 1},
		tree.Node{ID: "u1", Kind: tree.KindFolder, ParentID: "r1", Order: 2},
		tree.Node{ID: "u2", Kind: tree.KindFolder, ParentID: "wk1", Order: 0},
		tree.Node{ID: "u3", Kind: tree.KindFolder, ParentID: "u1", Order: 0},
	)
	old.Folders = append(old.Folders,
		tree.Folder{ID: "u1", Name: "Under repo", HomeID: "home1"},
		tree.Folder{ID: "u2", Name: "Under worktree", HomeID: "home1"},
		tree.Folder{ID: "u3", Name: "Under that", HomeID: "home1"},
	)
	written := spacecorpus.NewRecordedSpaces()

	require.NoError(t, RunSpaces(t, testutil.FixtureHome(t), spacecorpus.SnapshotSource{Home: old}, written))

	for _, id := range []string{"u1", "u2", "u3"} {
		assert.NotContains(t, written.Folders, id)
	}
	for id, f := range written.Folders {
		if f.Parent != "" {
			assert.Contains(t, written.Folders, f.Parent, id)
		}
	}
}

func RunSpaces(
	t *testing.T,
	h home.Home,
	source spacecorpus.SnapshotSource,
	destination space.Destination,
) error {
	t.Helper()
	return viewhome.RunSteps(t, h, apply.Routines{
		viewhome.SpacesStep: space.Impl(source, destination),
	})
}
