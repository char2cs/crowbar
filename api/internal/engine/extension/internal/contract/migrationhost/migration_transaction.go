package migrationhost

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
)

type migrationTransaction struct {
	handoff HandoffStore
}

func NewTransaction(
	handoff HandoffStore,
) migratorport.ExportMigrateStorage {
	return &migrationTransaction{handoff: handoff}
}

func (t *migrationTransaction) Transact(
	ctx context.Context,
	owner extension.ID,
	run func(ctx context.Context) error,
) error {
	journal := storageport.NewStorageJournal(owner)
	err := run(storageport.WithJournal(ctx, journal))
	if err == nil {
		err = t.handoff.Discard(ctx, owner)
	}
	if err == nil {
		return nil
	}
	return errors.Join(err, journal.Rollback(context.WithoutCancel(ctx)))
}
