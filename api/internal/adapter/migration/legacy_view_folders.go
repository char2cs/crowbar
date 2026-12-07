package migration

import (
	"context"
	"fmt"
	"slices"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

const (
	foldersTable     = "folders"
	homeIDColumn     = "home_id"
	absentHomeColumn = "''"
)

type legacyViewFolders struct {
	db *gormdb.DB
}

func NewLegacyViewFolders(
	db *gormdb.DB,
) LegacyFolders {
	return &legacyViewFolders{db: db}
}

func (v *legacyViewFolders) Folders(
	ctx context.Context,
) (
	folders []tree.Folder,
	err error,
) {
	columns, err := v.columns(ctx)
	if err != nil || len(columns) == 0 {
		return nil, err
	}
	home := absentHomeColumn
	if slices.Contains(columns, homeIDColumn) {
		home = homeIDColumn
	}
	var rows []legacyViewFolderRow
	query := "SELECT id, name, repo_id, " + home + " AS home_id FROM " + foldersTable + " ORDER BY id"
	if err = v.db.WithContext(ctx).Raw(query).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("migration: read folders: %w", err)
	}
	folders = make([]tree.Folder, len(rows))
	for i, row := range rows {
		folders[i] = tree.Folder{ID: row.ID, Name: row.Name, RepoID: row.RepoID, HomeID: row.HomeID}
	}
	return folders, nil
}

func (v *legacyViewFolders) columns(
	ctx context.Context,
) (
	columns []string,
	err error,
) {
	query := "SELECT name FROM pragma_table_info('" + foldersTable + "')"
	if err = v.db.WithContext(ctx).Raw(query).Scan(&columns).Error; err != nil {
		return nil, fmt.Errorf("migration: look for the folders table: %w", err)
	}
	return columns, nil
}
