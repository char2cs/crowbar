package migration

import (
	"context"
	"encoding/json"
	"fmt"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const workspacesTable = "read_workspaces"

type legacyStoreRecords struct {
	view       *gormdb.DB
	workspaces *gormdb.DB
}

func NewLegacyStoreRecords(
	view *gormdb.DB,
	workspaces *gormdb.DB,
) LegacyRecords {
	return &legacyStoreRecords{view: view, workspaces: workspaces}
}

func (r *legacyStoreRecords) Projects(
	ctx context.Context,
) (
	projects []domain.Project,
	err error,
) {
	return readRows[domain.Project](ctx, r.view, domain.Project{}.TableName(), "projects")
}

func (r *legacyStoreRecords) Repos(
	ctx context.Context,
) (
	repos []domain.Repository,
	err error,
) {
	return readRows[domain.Repository](ctx, r.view, domain.Repository{}.TableName(), "repositories")
}

func (r *legacyStoreRecords) Workspaces(
	ctx context.Context,
) (
	workspaces []domain.Workspace,
	err error,
) {
	rows, err := readRows[legacyWorkspaceRow](ctx, r.workspaces, workspacesTable, "workspaces")
	if err != nil {
		return nil, err
	}
	workspaces = make([]domain.Workspace, len(rows))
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
	present, err := hasTable(ctx, db, table)
	if err != nil || !present {
		return nil, err
	}
	if err = db.WithContext(ctx).Table(table).Order("id").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("migration: read %s: %w", what, err)
	}
	return rows, nil
}

func hasTable(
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
