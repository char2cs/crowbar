package sqlite

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	gormdb "gorm.io/gorm"
)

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

func OpenExisting(
	path string,
) (
	db *gormdb.DB,
	err error,
) {
	_, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("migration: %s: %w", path, err)
	}
	db, err = OpenDB(path)
	if err != nil {
		return nil, fmt.Errorf("migration: open %s: %w", path, err)
	}
	return db, nil
}
