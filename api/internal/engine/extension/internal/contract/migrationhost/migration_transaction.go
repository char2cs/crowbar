package migrationhost

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
)

type MigrationTransaction struct {
	handoff *MigrationStore
}

func NewMigrationTransaction(
	handoff *MigrationStore,
) *MigrationTransaction {
	return &MigrationTransaction{handoff: handoff}
}

func (t *MigrationTransaction) Transact(
	ctx context.Context,
	extension extension.ID,
	run func(ctx context.Context) error,
) error {
	journal := storageport.NewStorageJournal(extension)
	err := run(storageport.WithJournal(ctx, journal))
	if err == nil {
		err = t.handoff.Discard(ctx, extension)
	}
	if err == nil {
		return nil
	}
	return errors.Join(err, journal.Rollback(context.WithoutCancel(ctx)))
}
