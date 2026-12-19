package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

type Handoff struct {
	store *contract.MigrationStore
	owner extension.ID
}

func NewHandoff(
	stores Stores,
	owner extension.ID,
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
