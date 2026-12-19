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
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Stores struct {
	Idempotency port.Store[idempotency.Record, string]
	Migration   port.Store[contract.MigrationRecord, string]
	Constraints port.Store[constraint.Record, string]
	Revisions   port.StoreAtomic[decoration.RevisionRecord, string]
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
