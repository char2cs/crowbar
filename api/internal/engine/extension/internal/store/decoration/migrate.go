package decoration

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
)

func Migrate(
	db *gorm.DB,
) error {
	if err := db.AutoMigrate(&persisted.EntryRecord{}, &persisted.RevisionRecord{}); err != nil {
		return fmt.Errorf("decoration: migrate: %w", err)
	}
	return nil
}
