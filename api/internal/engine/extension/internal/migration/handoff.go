package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type handoff struct {
	store *migrationhost.MigrationStore
	owner extension.ID
}

func NewHandoff(
	records portstore.Keyed[migrationhost.MigrationRecord, string],
	owner extension.ID,
) interface {
	Put(
		ctx context.Context,
		key string,
		value []byte,
	) error
} {
	return &handoff{store: migrationhost.NewMigrationStore(records), owner: owner}
}

func (h *handoff) Put(
	ctx context.Context,
	key string,
	value []byte,
) error {
	return h.store.Put(ctx, h.owner, key, value)
}
