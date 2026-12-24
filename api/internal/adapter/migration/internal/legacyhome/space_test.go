package legacyhome

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/classifier"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func classified(
	source fakeSources,
) (
	snapshot.Snapshot,
	error,
) {
	legacyFacts, err := readHome(context.Background(), source, source)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	return classifier.Classify(legacyFacts), nil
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

	snap, err := NewSpace().Snapshot(t.Context(), h)

	require.NoError(t, err)
	assert.Empty(t, snap.Home.Projects)
	assert.NoFileExists(t, location.ViewPath(h))
}

func TestLegacySpaceSource_ReadsTheProjectsOfTheLegacyStore(t *testing.T) {
	h := testutil.FixtureHome(t)
	execViewDB(t, h, projectsDDL)

	snap, err := NewSpace().Snapshot(t.Context(), h)

	require.NoError(t, err)
	assert.Equal(t, []legacy.Project{{ID: "p1", Name: "One", Path: "/one"}}, snap.Home.Projects)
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

func TestImplyPlaces_GivesDevelopRowsTheParentTheirIDsImply(t *testing.T) {
	facts := snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "home1", Kind: legacy.KindHome},
			{ID: "main", RepositoryID: "r1", IsDefault: true},
			{ID: "side", RepositoryID: "r1"},
		},
		Folders: []tree.Folder{{ID: "f1", RepositoryID: "r1"}, {ID: "f2", RepositoryID: "r1"}},
		Nodes: []tree.Node{
			{ID: "side", Kind: tree.KindWorkspace, Order: 4},
			{ID: "f2", Kind: tree.KindFolder, ParentID: "f1"},
		},
		Chats: []tree.Chat{
			{ID: "at-home", Workspace: "home1"},
			{ID: "on-main", Workspace: "main", Placement: tree.Placement{Order: 2}},
			{ID: "nested", Workspace: "main", Placement: tree.Placement{ParentID: "on-main"}},
		},
	}

	implyPlaces(&facts, nil, nil)

	assert.ElementsMatch(t, []tree.Node{
		{ID: "main", Kind: tree.KindWorkspace, ParentID: "r1"},
		{ID: "side", Kind: tree.KindWorkspace, ParentID: "r1", Order: 2},
		{ID: "f1", Kind: tree.KindFolder, ParentID: "r1"},
		{ID: "f2", Kind: tree.KindFolder, ParentID: "f1"},
	}, facts.Nodes)
	assert.Equal(t, []tree.Chat{
		{ID: "at-home", Workspace: "home1"},
		{ID: "on-main", Workspace: "main", Placement: tree.Placement{ParentID: "main", Order: 1}},
		{ID: "nested", Workspace: "main", Placement: tree.Placement{ParentID: "on-main"}},
	}, facts.Chats)
}

func TestKeepUnread_KeepsAChatWhoseHistoryDoesNotReplayButHasARecord(t *testing.T) {
	facts := snapshot.Home{UnreadChats: []string{"recorded", "unknown"}}
	records := []legacy.ChatRecord{{ID: "recorded", WorkspaceRef: "main"}}
	places := map[string]tree.Placement{"recorded": {ParentID: "f1", Order: 3}}

	keepUnread(records, places, &facts)

	assert.Equal(t, []string{"unknown"}, facts.UnreadChats)
	assert.Equal(t, []tree.Chat{{ID: "recorded", Workspace: "main", Placement: tree.Placement{ParentID: "f1", Order: 3}}}, facts.Chats)
}

func TestLegacySpaceSource_ReadsTheNodesAndFoldersOfAHomeOlderThanTheTree(t *testing.T) {
	h := testutil.FixtureHome(t)
	execViewDB(t, h, projectsDDL+";CREATE TABLE folders (id TEXT, name TEXT, repo_id TEXT);INSERT INTO folders VALUES ('f1','Ideas','')")
	writeEvent(t, filepath.Join(h.Events(), "node.db"), "c1",
		`{"version":1,"schema_version":1,"patches":[{"op":"replace","path":"/id","value":"c1"},{"op":"replace","path":"/kind","value":"chat"},{"op":"add","path":"/parentId","value":"f1"},{"op":"replace","path":"/order","value":2}]}`)

	snap, err := NewSpace().Snapshot(t.Context(), h)

	require.NoError(t, err)
	assert.Equal(t, []tree.Node{{ID: "c1", Kind: tree.KindChat, ParentID: "f1", Order: 2}, {ID: "f1", Kind: tree.KindFolder}}, snap.Home.Nodes)
	assert.Equal(t, []tree.Folder{{ID: "f1", Name: "Ideas"}}, snap.Home.Folders)
}

func writeEvent(
	t *testing.T,
	path string,
	aggregate string,
	event string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), location.StoreDirMode))
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	require.NoError(t, db.Exec("CREATE TABLE events (aggregate_id text, version integer, data blob NOT NULL, PRIMARY KEY (aggregate_id, version))").Error)
	require.NoError(t, db.Exec("INSERT INTO events VALUES (?, 1, ?)", "events:"+aggregate, []byte(event)).Error)
	require.NoError(t, location.Close(db))
}

func TestImplyPlaces_AWorktreeOwnerSitsInItsFolderAndAForkStaysUnderItsSource(t *testing.T) {
	facts := snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "source", RepositoryID: "r1"},
			{ID: "fork", RepositoryID: "r1", ParentID: "source"},
		},
		Nodes: []tree.Node{},
		Chats: []tree.Chat{
			{ID: "owner", Workspace: "fork", Placement: tree.Placement{ParentID: "source", Order: 1}},
		},
	}
	records := []legacy.ChatRecord{{ID: "owner", WorkspaceRef: "fork", IsWorkspaceOwner: true}}

	implyPlaces(&facts, records, nil)

	assert.ElementsMatch(t, []tree.Node{
		{ID: "source", Kind: tree.KindWorkspace, ParentID: "r1"},
		{ID: "fork", Kind: tree.KindWorkspace, ParentID: "source"},
	}, facts.Nodes)
	assert.Equal(t, []tree.Chat{{ID: "owner", Workspace: "fork", Placement: tree.Placement{ParentID: "fork", Order: math.MaxInt32}}}, facts.Chats)
}

func TestImplyPlaces_AChatWithNoWorkspaceAtTheTopStaysInItsProject(t *testing.T) {
	facts := snapshot.Home{
		Workspaces: []legacy.Workspace{{ID: "home1", ProjectID: "p1", Kind: legacy.KindHome}},
		Chats:      []tree.Chat{{ID: "loose"}},
	}

	implyPlaces(&facts, nil, map[string]string{"loose": "p1"})

	assert.Equal(t, []tree.Chat{{ID: "loose", Workspace: "home1"}}, facts.Chats)
}

func TestImplyPlaces_AWorktreeNeverEndsUpInsideItself(t *testing.T) {
	tests := []struct {
		name  string
		under string
	}{
		{"filed under the owner of its own fork", "fork-owner"},
		{"filed under its own owner", "source-owner"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := snapshot.Home{
				Workspaces: []legacy.Workspace{
					{ID: "source", RepositoryID: "r1"},
					{ID: "fork", RepositoryID: "r1", ParentID: "source"},
				},
				Nodes: []tree.Node{{ID: "source", Kind: tree.KindWorkspace, ParentID: tt.under}},
				Chats: []tree.Chat{{ID: "source-owner", Workspace: "source"}, {ID: "fork-owner", Workspace: "fork"}},
			}
			records := []legacy.ChatRecord{
				{ID: "source-owner", WorkspaceRef: "source", IsWorkspaceOwner: true},
				{ID: "fork-owner", WorkspaceRef: "fork", IsWorkspaceOwner: true},
			}

			implyPlaces(&facts, records, nil)

			assert.ElementsMatch(t, []tree.Node{
				{ID: "source", Kind: tree.KindWorkspace, ParentID: "r1"},
				{ID: "fork", Kind: tree.KindWorkspace, ParentID: "source"},
			}, facts.Nodes)
		})
	}
}

func TestImplyPlaces_AChatWithNoWorkspaceUnderAMissingRowGoesToItsProject(t *testing.T) {
	facts := snapshot.Home{
		Workspaces: []legacy.Workspace{{ID: "home1", ProjectID: "p1", Kind: legacy.KindHome}},
		Chats:      []tree.Chat{{ID: "loose", Placement: tree.Placement{ParentID: "gone"}}},
	}

	implyPlaces(&facts, nil, map[string]string{"loose": "p1"})

	assert.Equal(t, []tree.Chat{{ID: "loose", Workspace: "home1"}}, facts.Chats)
}

func TestImplyPlaces_AWorktreeFiledUnderAThreadOfItsOwnForkStaysAtItsRepository(t *testing.T) {
	facts := snapshot.Home{
		Workspaces: []legacy.Workspace{
			{ID: "source", RepositoryID: "r1"},
			{ID: "fork", RepositoryID: "r1", ParentID: "source", Status: legacy.StatusLocked},
		},
		Chats: []tree.Chat{
			{ID: "source-owner", Workspace: "source", Placement: tree.Placement{ParentID: "beside"}},
			{ID: "beside", Workspace: "source", Placement: tree.Placement{ParentID: "of-fork"}},
			{ID: "of-fork", Workspace: "fork", Placement: tree.Placement{ParentID: "gone"}},
		},
	}
	records := []legacy.ChatRecord{{ID: "source-owner", WorkspaceRef: "source", IsWorkspaceOwner: true}}

	implyPlaces(&facts, records, nil)

	assert.Contains(t, facts.Nodes, tree.Node{ID: "source", Kind: tree.KindWorkspace, ParentID: "r1", Order: 1})
}
