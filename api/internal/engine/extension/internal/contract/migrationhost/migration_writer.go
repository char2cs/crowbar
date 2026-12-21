package migrationhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type MigrationWriter struct {
	store *MigrationStore
	owner extension.ID
}

func (s *MigrationStore) Writer(
	owner extension.ID,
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
