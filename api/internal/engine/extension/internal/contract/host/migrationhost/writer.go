package migrationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Writer struct {
	store *Store
	owner domain.ExtensionID
}

func (s *Store) Writer(
	owner domain.ExtensionID,
) *Writer {
	return &Writer{store: s, owner: owner}
}

func (w *Writer) Put(
	ctx context.Context,
	key string,
	value []byte,
) error {
	return w.store.Put(ctx, w.owner, key, value)
}
