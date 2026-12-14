package migration

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	gormdb "gorm.io/gorm"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

func openExistingDB(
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
	db, err = storesqlite.OpenDB(path)
	if err != nil {
		return nil, fmt.Errorf("migration: open %s: %w", path, err)
	}
	return db, nil
}

func closeExistingDB(
	db *gormdb.DB,
) (
	err error,
) {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("migration: database handle: %w", err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("migration: close database: %w", err)
	}
	return nil
}
