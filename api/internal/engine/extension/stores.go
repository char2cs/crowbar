package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Stores struct {
	Idempotency store.Store[IdempotencyRecord, string]
	Migration   store.Store[MigrationRecord, string]
	Constraints store.Store[ConstraintRecord, string]
	Revisions   store.StoreAtomic[RevisionRecord, string]
}
