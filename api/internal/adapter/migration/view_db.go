package migration

import (
	"fmt"
	"path/filepath"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func viewDBPath(
	h home.Home,
) (
	path string,
) {
	return filepath.Join(h.State(), viewDBFile)
}

func closeDB(
	db *gormdb.DB,
) (
	err error,
) {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("migration: %s handle: %w", viewDBFile, err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("migration: close %s: %w", viewDBFile, err)
	}
	return nil
}
