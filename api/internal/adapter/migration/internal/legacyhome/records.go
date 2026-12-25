package legacyhome

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

const workspacesTable = "read_workspaces"

type records struct {
	view       *gormdb.DB
	workspaces *gormdb.DB
}

func newRecords(
	view *gormdb.DB,
	workspaces *gormdb.DB,
) *records {
	return &records{view: view, workspaces: workspaces}
}

func (r *records) Projects(
	ctx context.Context,
) (
	projects []legacy.Project,
	err error,
) {
	projects, err = readRows[legacy.Project](ctx, r.view, legacy.Project{}.TableName(), "projects")
	for i := range projects {
		projects[i].Path = linksResolved(projects[i].Path)
	}
	return projects, err
}

func (r *records) Repos(
	ctx context.Context,
) (
	repos []legacy.Repository,
	err error,
) {
	repos, err = readRows[legacy.Repository](ctx, r.view, legacy.Repository{}.TableName(), "repositories")
	for i := range repos {
		repos[i].Path = linksResolved(repos[i].Path)
	}
	return repos, err
}

func linksResolved(
	path string,
) string {
	resolved, err := filepath.EvalSymlinks(path)
	unlinked := err != nil || resolved == filepath.Clean(path)
	if unlinked {
		return path
	}
	return resolved
}

func (r *records) Workspaces(
	ctx context.Context,
) (
	workspaces []legacy.Workspace,
	err error,
) {
	rows, err := readRows[Row](ctx, r.workspaces, workspacesTable, "workspaces")
	if err != nil {
		return nil, err
	}
	workspaces = make([]legacy.Workspace, len(rows))
	for i, row := range rows {
		if err = json.Unmarshal(row.Data, &workspaces[i]); err != nil {
			return nil, fmt.Errorf("migration: read workspaces: row %s: %w", row.ID, err)
		}
	}
	return workspaces, nil
}

func readRows[T any](
	ctx context.Context,
	db *gormdb.DB,
	table string,
	what string,
) (
	rows []T,
	err error,
) {
	present, err := sqlite.HasTable(ctx, db, table)
	if err != nil || !present {
		return nil, err
	}
	if err = db.WithContext(ctx).Table(table).Order("id").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("migration: read %s: %w", what, err)
	}
	return rows, nil
}

const foldersTable = "folders"

func (r *records) OlderFolders(
	ctx context.Context,
) (
	folders []tree.Folder,
	err error,
) {
	present, err := sqlite.HasTable(ctx, r.view, foldersTable)
	if err != nil || !present {
		return nil, err
	}
	var rows []struct {
		ID           string
		Name         string
		RepositoryID string `gorm:"column:repo_id"`
		HomeID       string
	}
	home := "''"
	if r.view.Migrator().HasColumn(foldersTable, "home_id") {
		home = "home_id"
	}
	err = r.view.WithContext(ctx).Raw("SELECT id, name, repo_id, " + home + " AS home_id FROM folders ORDER BY id").Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("migration: read folders: %w", err)
	}
	for _, row := range rows {
		folders = append(folders, tree.Folder{ID: row.ID, Name: row.Name, RepositoryID: row.RepositoryID, HomeID: row.HomeID})
	}
	return folders, nil
}
