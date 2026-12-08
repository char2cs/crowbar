package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type MigrationWriter struct {
	store *MigrationStore
	owner domain.ExtensionID
}

func (s *MigrationStore) Writer(
	owner domain.ExtensionID,
) *MigrationWriter {
	return &MigrationWriter{store: s, owner: owner}
}

func (w *MigrationWriter) Put(
	ctx context.Context,
	key string,
	value []byte,
) error {
	return w.store.Put(ctx, w.owner, key, value)
}
