package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

type Handoff struct {
	store *contract.MigrationStore
	owner domain.ExtensionID
}

func NewHandoff(
	stores Stores,
	owner domain.ExtensionID,
) *Handoff {
	return &Handoff{store: contract.NewMigrationStore(stores.Migration), owner: owner}
}

func (h *Handoff) Put(
	ctx context.Context,
	key string,
	value []byte,
) error {
	return h.store.Put(ctx, h.owner, key, value)
}
