package wire

import (
	"context"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Stores struct {
	Idempotency portstore.Keyed[idempotency.Record, string]
	Migration   portstore.Keyed[contract.MigrationRecord, string]
	Constraints portstore.Keyed[constraint.Record, string]
	Revisions   portstore.Atomic[decoration.RevisionRecord, string]
}

func (s Stores) Handoff(
	owner domain.ExtensionID,
) interface {
	Put(
		ctx context.Context,
		key string,
		value []byte,
	) error
} {
	return migration.NewHandoff(s.Migration, owner)
}

func (Stores) Migrate(
	db *gorm.DB,
) error {
	return decoration.Migrate(db)
}
