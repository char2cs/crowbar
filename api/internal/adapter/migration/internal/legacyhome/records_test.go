package legacyhome

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

func openView(
	t *testing.T,
) (
	db *gormdb.DB,
) {
	t.Helper()
	db, err := storesqlite.OpenDB(filepath.Join(t.TempDir(), "view.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})
	return db
}

func TestLegacyStoreRecords_ReadsEveryRecordKind(t *testing.T) {
	view, workspaces := openView(t), openView(t)
	require.NoError(t, view.Exec(
		"CREATE TABLE projects (id TEXT PRIMARY KEY, name TEXT, path TEXT, last_activity DATETIME, `order` INTEGER,"+
			" avatar_has_icon NUMERIC, avatar_version INTEGER, avatar_emoji TEXT, deleting NUMERIC);"+
			"INSERT INTO projects (id, name, path, `order`, deleting) VALUES ('p2','Two','/two',1,1),('p1','One','/one',0,0)",
	).Error)
	require.NoError(t, view.Exec(
		"CREATE TABLE repositories (id TEXT PRIMARY KEY, project_id TEXT, name TEXT, path TEXT, default_branch TEXT);"+
			"INSERT INTO repositories (id, project_id, name, path) VALUES ('r1','p1','Repo','/one/repo')",
	).Error)
	require.NoError(t, workspaces.Exec(
		"CREATE TABLE read_workspaces (id TEXT PRIMARY KEY, data BLOB);"+
			`INSERT INTO read_workspaces VALUES ('w1', '{"id":"w1","projectId":"p1","kind":"home"}')`,
	).Error)
	records := newRecords(view, workspaces)

	projects, projectErr := records.Projects(context.Background())
	repos, repoErr := records.Repos(context.Background())
	got, workspaceErr := records.Workspaces(context.Background())

	require.NoError(t, projectErr)
	require.NoError(t, repoErr)
	require.NoError(t, workspaceErr)
	require.Len(t, projects, 2)
	assert.Equal(t, "p1", projects[0].ID)
	assert.True(t, projects[1].Deleting)
	assert.Equal(t, []legacy.Repository{{ID: "r1", ProjectID: "p1", Name: "Repo", Path: "/one/repo"}}, repos)
	require.Len(t, got, 1)
	assert.Equal(t, legacy.Workspace{ID: "w1", ProjectID: "p1", Kind: legacy.KindHome}, got[0])
}

func TestLegacyStoreRecords_ResolvesLinkedProjectAndRepositoryPaths(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	real, link := filepath.Join(base, "real"), filepath.Join(base, "link")
	require.NoError(t, os.MkdirAll(filepath.Join(real, "repo"), 0o700))
	require.NoError(t, os.Symlink(real, link))
	view := openView(t)
	require.NoError(t, view.Exec("CREATE TABLE projects (id TEXT PRIMARY KEY, path TEXT)").Error)
	require.NoError(t, view.Exec("INSERT INTO projects VALUES ('p1', ?), ('p2', '/unmounted//disk/')", link).Error)
	require.NoError(t, view.Exec("CREATE TABLE repositories (id TEXT PRIMARY KEY, path TEXT)").Error)
	require.NoError(t, view.Exec("INSERT INTO repositories VALUES ('r1', ?)", filepath.Join(link, "repo")).Error)
	records := newRecords(view, openView(t))

	projects, projectErr := records.Projects(context.Background())
	repos, repoErr := records.Repos(context.Background())

	require.NoError(t, projectErr)
	require.NoError(t, repoErr)
	assert.Equal(t, []legacy.Project{{ID: "p1", Path: real}, {ID: "p2", Path: "/unmounted//disk/"}}, projects)
	assert.Equal(t, []legacy.Repository{{ID: "r1", Path: filepath.Join(real, "repo")}}, repos)
}

func TestLegacyStoreRecords_AFreshHomeHoldsNothing(t *testing.T) {
	records := newRecords(openView(t), openView(t))

	projects, projectErr := records.Projects(context.Background())
	repos, repoErr := records.Repos(context.Background())
	workspaces, workspaceErr := records.Workspaces(context.Background())

	require.NoError(t, projectErr)
	require.NoError(t, repoErr)
	require.NoError(t, workspaceErr)
	assert.Empty(t, projects)
	assert.Empty(t, repos)
	assert.Empty(t, workspaces)
}

func TestLegacyStoreRecords_AWorkspaceRowThatDoesNotDecodeFailsNamingIt(t *testing.T) {
	workspaces := openView(t)
	require.NoError(t, workspaces.Exec(
		"CREATE TABLE read_workspaces (id TEXT PRIMARY KEY, data BLOB);INSERT INTO read_workspaces VALUES ('w9', 'nope')",
	).Error)

	_, err := newRecords(openView(t), workspaces).Workspaces(context.Background())

	assert.ErrorContains(t, err, "w9")
}
