package legacyhome

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/classifier"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func classified(
	source fakeSources,
) (
	snapshot.Snapshot,
	error,
) {
	home, err := readHome(context.Background(), source, source)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	return classifier.Classify(home), nil
}

func classOf(
	got snapshot.Snapshot,
	id string,
) (
	class snapshot.Class,
) {
	for _, row := range got.Rows {
		if row.ID == id {
			return row.Class
		}
	}
	return ""
}

func baseHome() snapshot.Home {
	epoch := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return snapshot.Home{
		Projects: []legacy.Project{{ID: "p1", Path: "/code/p1"}},
		Workspaces: []legacy.Workspace{
			{ID: "home1", ProjectID: "p1", Kind: legacy.KindHome, CreatedAt: epoch},
		},
		Repos: []legacy.Repository{{ID: "r1", ProjectID: "p1", Path: "/code/p1/r1"}},
		Nodes: []tree.Node{{ID: "r1", Kind: tree.KindRepo}},
	}
}

func execViewDB(
	t *testing.T,
	h home.Home,
	statement string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(h.State(), 0o700))
	db, err := sqlite.OpenDB(location.ViewPath(h))
	require.NoError(t, err)
	require.NoError(t, db.Exec(statement).Error)
	require.NoError(t, location.Close(db))
}

const projectsDDL = "CREATE TABLE projects (id TEXT PRIMARY KEY, name TEXT, path TEXT, last_activity DATETIME, `order` INTEGER," +
	" avatar_has_icon NUMERIC, avatar_version INTEGER, avatar_emoji TEXT, deleting NUMERIC);" +
	"INSERT INTO projects (id, name, path, `order`, deleting) VALUES ('p1','One','/one',0,0)"

func TestLegacySpaceSource_AHomeWithoutALegacyStoreHoldsNothing(t *testing.T) {
	h := testutil.FixtureHome(t)

	snapshot, err := NewSpace().Snapshot(t.Context(), h)

	require.NoError(t, err)
	assert.Empty(t, snapshot.Home.Projects)
	assert.NoFileExists(t, location.ViewPath(h))
}

func TestLegacySpaceSource_ReadsTheProjectsOfTheLegacyStore(t *testing.T) {
	h := testutil.FixtureHome(t)
	execViewDB(t, h, projectsDDL)

	snapshot, err := NewSpace().Snapshot(t.Context(), h)

	require.NoError(t, err)
	assert.Equal(t, []legacy.Project{{ID: "p1", Name: "One", Path: "/one"}}, snapshot.Home.Projects)
}

func TestLegacySpaceSource_KeepsWhatItReadAfterTheStoreIsGone(t *testing.T) {
	h := testutil.FixtureHome(t)
	execViewDB(t, h, projectsDDL)
	source := NewSpace()
	first, err := source.Snapshot(t.Context(), h)
	require.NoError(t, err)
	require.NoError(t, os.Remove(location.ViewPath(h)))

	second, err := source.Snapshot(t.Context(), h)

	require.NoError(t, err)
	assert.Equal(t, first, second)
	assert.NoFileExists(t, location.ViewPath(h))
}

var errBroken = errors.New("broken source")

type fakeSources struct {
	home   snapshot.Home
	failAt string
}

func (f fakeSources) fail(
	name string,
) (
	err error,
) {
	if f.failAt == name {
		return errBroken
	}
	return nil
}

func (f fakeSources) Projects(
	context.Context,
) (
	[]legacy.Project,
	error,
) {
	return f.home.Projects, f.fail("projects")
}

func (f fakeSources) Workspaces(
	context.Context,
) (
	[]legacy.Workspace,
	error,
) {
	return f.home.Workspaces, f.fail("workspaces")
}

func (f fakeSources) Repos(
	context.Context,
) (
	[]legacy.Repository,
	error,
) {
	return f.home.Repos, f.fail("repos")
}

func (f fakeSources) Chats(
	context.Context,
) (
	[]tree.Chat,
	[]string,
	error,
) {
	return f.home.Chats, f.home.UnreadChats, f.fail("chats")
}

func (f fakeSources) Nodes(
	context.Context,
) (
	[]tree.Node,
	error,
) {
	return f.home.Nodes, f.fail("nodes")
}

func (f fakeSources) Folders(
	context.Context,
) (
	[]tree.Folder,
	error,
) {
	return f.home.Folders, f.fail("folders")
}

func TestReadLegacy_ClassifiesWhatTheSourcesHold(t *testing.T) {
	h := baseHome()
	h.Chats = []tree.Chat{{ID: "c1", Workspace: "home1"}}

	got, err := classified(fakeSources{home: h})

	require.NoError(t, err)
	assert.Equal(t, h, got.Home)
	assert.Equal(t, snapshot.ClassChat, classOf(got, "c1"))
}

func TestReadLegacy_AFreshHomeIsEmpty(t *testing.T) {
	got, err := classified(fakeSources{})

	require.NoError(t, err)
	assert.Empty(t, got.Rows)
	assert.Empty(t, got.Trees)
}

func TestReadLegacy_AFailingSourceNamesItself(t *testing.T) {
	for _, name := range []string{"projects", "workspaces", "repos", "chats", "nodes", "folders"} {
		t.Run(name, func(t *testing.T) {
			_, err := classified(fakeSources{failAt: name})

			require.ErrorIs(t, err, errBroken)
			assert.ErrorContains(t, err, name)
		})
	}
}
