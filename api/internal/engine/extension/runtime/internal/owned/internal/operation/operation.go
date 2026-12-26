package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
)

type operation struct {
	witoperations.Operation
	ledger lease.Ledger
}

func (owned *operation) Drop(ctx context.Context) (err error) {
	owned.ledger.Forget(owned)
	return owned.Operation.Drop(ctx)
}

func (owned *operation) Release(ctx context.Context) (err error) {
	return owned.Operation.Drop(ctx)
}
