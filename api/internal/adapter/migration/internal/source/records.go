package source

import (
	"context"
	"encoding/json"
	"fmt"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

const workspacesTable = "read_workspaces"

type Records struct {
	view       *gormdb.DB
	workspaces *gormdb.DB
}

func NewRecords(
	view *gormdb.DB,
	workspaces *gormdb.DB,
) workspace.Records {
	return &Records{view: view, workspaces: workspaces}
}

func (r *Records) Projects(
	ctx context.Context,
) (
	projects []workspace.Project,
	err error,
) {
	return readRows[workspace.Project](ctx, r.view, workspace.Project{}.TableName(), "projects")
}

func (r *Records) Repos(
	ctx context.Context,
) (
	repos []workspace.Repository,
	err error,
) {
	return readRows[workspace.Repository](ctx, r.view, workspace.Repository{}.TableName(), "repositories")
}

func (r *Records) Workspaces(
	ctx context.Context,
) (
	workspaces []workspace.Workspace,
	err error,
) {
	rows, err := readRows[workspace.Row](ctx, r.workspaces, workspacesTable, "workspaces")
	if err != nil {
		return nil, err
	}
	workspaces = make([]workspace.Workspace, len(rows))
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
	present, err := HasTable(ctx, db, table)
	if err != nil || !present {
		return nil, err
	}
	if err = db.WithContext(ctx).Table(table).Order("id").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("migration: read %s: %w", what, err)
	}
	return rows, nil
}

func HasTable(
	ctx context.Context,
	db *gormdb.DB,
	table string,
) (
	present bool,
	err error,
) {
	var count int
	query := "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?"
	if err = db.WithContext(ctx).Raw(query, table).Scan(&count).Error; err != nil {
		return false, fmt.Errorf("migration: look for the %s table: %w", table, err)
	}
	return count > 0, nil
}
