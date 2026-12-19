package viewdb

import (
	"fmt"
	"path/filepath"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

const File = "view.db"

func Path(
	h home.Home,
) (
	path string,
) {
	return filepath.Join(h.State(), File)
}

func Close(
	db *gormdb.DB,
) (
	err error,
) {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("migration: %s handle: %w", File, err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("migration: close %s: %w", File, err)
	}
	return nil
}
