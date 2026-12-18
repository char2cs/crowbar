package migrationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Writer interface {
	Put(
		ctx context.Context,
		key string,
		value []byte,
	) error
}
type writer struct {
	store Store
	owner domain.ExtensionID
}

func (s *store) Writer(
	owner domain.ExtensionID,
) Writer {
	return &writer{store: s, owner: owner}
}

func (w *writer) Put(
	ctx context.Context,
	key string,
	value []byte,
) error {
	return w.store.Put(ctx, w.owner, key, value)
}
