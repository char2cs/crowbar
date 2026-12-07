package migration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestLegacyStoreRecords_ReadsEveryRecordKind(t *testing.T) {
	view, workspaces := openView(t), openView(t)
	require.NoError(t, view.Exec(
		"CREATE TABLE projects (id TEXT PRIMARY KEY, name TEXT, path TEXT, last_activity DATETIME, `order` INTEGER,"+
			" avatar_has_icon NUMERIC, avatar_version INTEGER, avatar_emoji TEXT, deleting NUMERIC);"+
			"INSERT INTO projects (id, name, path, `order`, deleting) VALUES ('p2','Two','/two',1,1),('p1','One','/one',0,0)").Error)
	require.NoError(t, view.Exec(
		"CREATE TABLE repositories (id TEXT PRIMARY KEY, project_id TEXT, name TEXT, path TEXT, default_branch TEXT);"+
			"INSERT INTO repositories (id, project_id, name, path) VALUES ('r1','p1','Repo','/one/repo')").Error)
	require.NoError(t, workspaces.Exec(
		"CREATE TABLE read_workspaces (id TEXT PRIMARY KEY, data BLOB);"+
			`INSERT INTO read_workspaces VALUES ('w1', '{"id":"w1","projectId":"p1","kind":"home"}')`).Error)
	records := migration.NewLegacyStoreRecords(view, workspaces)

	projects, projectErr := records.Projects(context.Background())
	repos, repoErr := records.Repos(context.Background())
	got, workspaceErr := records.Workspaces(context.Background())

	require.NoError(t, projectErr)
	require.NoError(t, repoErr)
	require.NoError(t, workspaceErr)
	require.Len(t, projects, 2)
	assert.Equal(t, "p1", projects[0].ID)
	assert.True(t, projects[1].Deleting)
	assert.Equal(t, []domain.Repository{{ID: "r1", ProjectID: "p1", Name: "Repo", Path: "/one/repo"}}, repos)
	require.Len(t, got, 1)
	assert.Equal(t, domain.Workspace{ID: "w1", ProjectID: "p1", Kind: domain.WorkspaceKindHome}, got[0])
}

func TestLegacyStoreRecords_AFreshHomeHoldsNothing(t *testing.T) {
	records := migration.NewLegacyStoreRecords(openView(t), openView(t))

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
		"CREATE TABLE read_workspaces (id TEXT PRIMARY KEY, data BLOB);INSERT INTO read_workspaces VALUES ('w9', 'nope')").Error)

	_, err := migration.NewLegacyStoreRecords(openView(t), workspaces).Workspaces(context.Background())

	assert.ErrorContains(t, err, "w9")
}
