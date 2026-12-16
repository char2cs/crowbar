package migration

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var errPutRefused = errors.New("destination refused the write")

type snapshotSource struct {
	home LegacyHome
}

func (s snapshotSource) Snapshot(
	context.Context,
	home.Home,
) (
	LegacySnapshot,
	error,
) {
	return Classify(s.home), nil
}

type recordedSpaces struct {
	spaces   map[string]space.Space
	folders  map[string]folder.Folder
	puts     []string
	failAt   string
	failOnce bool
}

func newRecordedSpaces() *recordedSpaces {
	return &recordedSpaces{spaces: map[string]space.Space{}, folders: map[string]folder.Folder{}}
}

func (r *recordedSpaces) Open(
	context.Context,
	home.Home,
) (
	SpaceSession,
	error,
) {
	return r, nil
}

func (r *recordedSpaces) PutSpace(
	_ context.Context,
	s space.Space,
) error {
	r.puts = append(r.puts, "space:"+s.ID)
	r.spaces[s.ID] = s
	return nil
}

func (r *recordedSpaces) PutFolder(
	_ context.Context,
	f folder.Folder,
) error {
	if r.failOnce && r.failAt == f.ID {
		r.failOnce = false
		return errPutRefused
	}
	r.puts = append(r.puts, "folder:"+f.ID)
	r.folders[f.ID] = f
	return nil
}

func (r *recordedSpaces) Close() error {
	return nil
}

func runSpaces(
	t *testing.T,
	h home.Home,
	source snapshotSource,
	destination SpaceDestination,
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
	impls[StepSpaces] = SpacesImpl(source, destination)
	return RunAll(context.Background(), sess, impls)
}

func spacesHome() LegacyHome {
	return LegacyHome{
		Projects: []legacyProject{
			{ID: "p1", Name: "Alpha", Path: "/code/p1", Order: 0, AvatarEmoji: "🚀"},
			{ID: "p2", Name: "Beta", Path: "/code/p2", Order: 1, AvatarHasIcon: true, AvatarVersion: 3},
		},
		Workspaces: []legacyWorkspace{
			{ID: "home1", ProjectID: "p1", Kind: legacyKindHome},
			{ID: "home2", ProjectID: "p2", Kind: legacyKindHome},
		},
		Repos: []legacyRepository{
			{ID: "r1", ProjectID: "p1", Name: "inside", Path: "/code/p1/inside"},
			{ID: "r2", ProjectID: "p1", Name: "elsewhere", Path: "/srv/elsewhere"},
		},
		Nodes: []legacyNode{
			{ID: "r1", Kind: legacyNodeKindRepo, ParentID: "f1", Order: 0},
			{ID: "r2", Kind: legacyNodeKindRepo, Order: 1},
			{ID: "f1", Kind: legacyNodeKindFolder, Order: 4},
			{ID: "f2", Kind: legacyNodeKindFolder, ParentID: "f1", Order: 2},
			{ID: "f3", Kind: legacyNodeKindFolder, ParentID: "r2", Order: 0},
			{ID: "f4", Kind: legacyNodeKindFolder, ParentID: "gone", Order: 7},
			{ID: "w1", Kind: legacyNodeKind("whiteboard"), ParentID: "f1", Name: "Board", Order: 3},
		},
		Folders: []legacyTreeFolder{
			{ID: "f1", Name: "Docs", HomeID: "home1"},
			{ID: "f2", Name: "Specs", HomeID: "home1"},
			{ID: "f3", Name: "Notes", RepositoryID: "r2"},
			{ID: "f4", Name: "Strays", HomeID: "home2"},
		},
	}
}

func TestSpacesImpl_CountsWhatItWrote(t *testing.T) {
	h := testutil.FixtureHome(t)

	require.NoError(t, runSpaces(t, h, snapshotSource{home: spacesHome()}, newRecordedSpaces()))

	cat, err := Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, Implemented, migrate.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, migrate.Counts{
		"spaces":         3,
		"rehung":         1,
		"repo_spaces":    1,
		"user_folders":   4,
		"unknown_shapes": 1,
	}, report.Last.Counts)
}

func TestSpacesImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := newRecordedSpaces()
	written.failAt, written.failOnce = "f2", true

	err := runSpaces(t, h, snapshotSource{home: spacesHome()}, written)
	var halt *migrate.Halt
	require.ErrorAs(t, err, &halt)
	first := len(written.puts)

	err = runSpaces(t, h, snapshotSource{home: spacesHome()}, written)
	require.NoError(t, err)

	seen := map[string]int{}
	for _, put := range written.puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
	assert.Greater(t, len(written.puts), first)
	assert.Contains(t, written.folders, "f2")
}

func TestSpacesImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := newRecordedSpaces()
	sess, err := Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	impl := SpacesImpl(snapshotSource{home: spacesHome()}, written)
	counts, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.puts)
}

func skipStep(
	context.Context,
	migrate.Env,
	*migrate.Checkpoints,
) (
	migrate.Counts,
	error,
) {
	return nil, nil
}

func TestSpacesImpl_LeavesFoldersBeneathOwnedFoldersToTheFoldersStep(t *testing.T) {
	legacy := spacesHome()
	legacy.Workspaces = append(legacy.Workspaces,
		legacyWorkspace{ID: "wk1", RepositoryID: "r1", ProjectID: "p1", RefName: "feat", CheckoutPath: "/code/p1/w1", Provisioning: legacyProvisioned},
	)
	legacy.Nodes = append(legacy.Nodes,
		legacyNode{ID: "wk1", Kind: legacyNodeKindWorkspace, ParentID: "r1", Order: 1},
		legacyNode{ID: "u1", Kind: legacyNodeKindFolder, ParentID: "r1", Order: 2},
		legacyNode{ID: "u2", Kind: legacyNodeKindFolder, ParentID: "wk1", Order: 0},
		legacyNode{ID: "u3", Kind: legacyNodeKindFolder, ParentID: "u1", Order: 0},
	)
	legacy.Folders = append(legacy.Folders,
		legacyTreeFolder{ID: "u1", Name: "Under repo", HomeID: "home1"},
		legacyTreeFolder{ID: "u2", Name: "Under worktree", HomeID: "home1"},
		legacyTreeFolder{ID: "u3", Name: "Under that", HomeID: "home1"},
	)
	written := newRecordedSpaces()

	require.NoError(t, runSpaces(t, testutil.FixtureHome(t), snapshotSource{home: legacy}, written))

	for _, id := range []string{"u1", "u2", "u3"} {
		assert.NotContains(t, written.folders, id)
	}
	for id, f := range written.folders {
		if f.Parent != "" {
			assert.Contains(t, written.folders, f.Parent, id)
		}
	}
}
