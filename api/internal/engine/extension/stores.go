package extension

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type Stores struct {
	Idempotency port.Store[IdempotencyRecord, string]
	Migration   port.Store[MigrationRecord, string]
	Constraints port.Store[ConstraintRecord, string]
	Revisions   port.StoreAtomic[RevisionRecord, string]
}
