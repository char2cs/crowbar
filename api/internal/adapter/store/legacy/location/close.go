package location

import (
	"fmt"

	gormdb "gorm.io/gorm"
)

func CloseGorm(
	db *gormdb.DB,
	what string,
) (
	err error,
) {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("%s: %s handle: %w", removeScope, what, err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("%s: close %s: %w", removeScope, what, err)
	}
	return nil
}

func CloseExisting(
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

func Close(
	db *gormdb.DB,
) (
	err error,
) {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("migration: %s handle: %w", ViewFile, err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("migration: close %s: %w", ViewFile, err)
	}
	return nil
}
