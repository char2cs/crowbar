package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Stores struct {
	Idempotency store.Keyed[IdempotencyRecord, string]
	Migration   store.Keyed[MigrationRecord, string]
	Constraints store.Keyed[ConstraintRecord, string]
	Revisions   store.Atomic[RevisionRecord, string]
}
