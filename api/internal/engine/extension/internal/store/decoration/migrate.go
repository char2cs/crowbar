package decoration

import (
	"fmt"

	"gorm.io/gorm"
)

func Migrate(
	db *gorm.DB,
) error {
	if err := db.AutoMigrate(&EntryRecord{}, &RevisionRecord{}); err != nil {
		return fmt.Errorf("decoration: migrate: %w", err)
	}
	return nil
}
