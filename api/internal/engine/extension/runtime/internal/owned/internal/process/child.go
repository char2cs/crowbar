package process

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
)

type child struct {
	witprocess.Child
	ledger lease.Ledger
}

func (owned *child) Drop(ctx context.Context) (err error) {
	owned.ledger.Forget(owned)
	return owned.Child.Drop(ctx)
}

func (owned *child) Release(ctx context.Context) (err error) {
	return errors.Join(owned.Kill(ctx), owned.Child.Drop(ctx))
}
