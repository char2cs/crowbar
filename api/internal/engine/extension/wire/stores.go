package wire

import (
	"context"

	alarmstore "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Stores struct {
	Alarms      alarmstore.Records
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

func Handoff(
	stores Stores,
	owner extension.ID,
) interface {
	Put(
		ctx context.Context,
		key string,
		value []byte,
	) error
} {
	return migration.NewHandoff(stores.Migration, owner)
}
