package process

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type child struct {
	wit.ProcessChild
	ledger lease.Ledger
}

func (owned *child) Drop(ctx context.Context) (err error) {
	owned.ledger.Forget(owned)
	return owned.ProcessChild.Drop(ctx)
}

func (owned *child) Release(ctx context.Context) (err error) {
	return errors.Join(owned.Kill(ctx), owned.ProcessChild.Drop(ctx))
}
