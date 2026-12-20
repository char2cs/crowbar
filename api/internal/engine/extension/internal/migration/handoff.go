package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

type handoff struct {
	store *contract.MigrationStore
	owner extension.ID
}

func NewHandoff(
	records portstore.Keyed[contract.MigrationRecord, string],
	owner extension.ID,
) interface {
	Put(
		ctx context.Context,
		key string,
		value []byte,
	) error
} {
	return &handoff{store: contract.NewMigrationStore(records), owner: owner}
}

func (h *handoff) Put(
	ctx context.Context,
	key string,
	value []byte,
) error {
	return h.store.Put(ctx, h.owner, key, value)
}
