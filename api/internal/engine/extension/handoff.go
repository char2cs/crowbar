package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
)

type Handoff struct {
	store *migrationhost.Store
	owner domain.ExtensionID
}

func NewHandoff(
	stores Stores,
	owner domain.ExtensionID,
) *Handoff {
	return &Handoff{store: migrationhost.NewStore(stores.Migration), owner: owner}
}

func (h *Handoff) Put(
	ctx context.Context,
	key string,
	value []byte,
) error {
	return h.store.Put(ctx, h.owner, key, value)
}
