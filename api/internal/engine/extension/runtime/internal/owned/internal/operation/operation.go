package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type operation struct {
	wit.OperationsOperation
	ledger lease.Ledger
}

func (owned *operation) Drop(ctx context.Context) (err error) {
	owned.ledger.Forget(owned)
	return owned.OperationsOperation.Drop(ctx)
}

func (owned *operation) Release(ctx context.Context) (err error) {
	return owned.OperationsOperation.Drop(ctx)
}
