package wire

import (
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Stores struct {
	Idempotency portstore.Keyed[idempotency.Record, string]
	Migration   portstore.Keyed[migrationhost.MigrationRecord, string]
	Constraints portstore.Keyed[constraint.Record, string]
	Revisions   portstore.Atomic[persisted.RevisionRecord, string]
}

func Migrate(
	db *gorm.DB,
) error {
	return decoration.Migrate(db)
}
