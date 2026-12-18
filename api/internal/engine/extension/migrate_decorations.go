package extension

import (
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
)

func MigrateDecorations(
	db *gorm.DB,
) error {
	return persisted.Migrate(db)
}
