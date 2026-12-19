package contract

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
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
	journal := newStorageJournal(extension)
	err := run(withJournal(ctx, journal))
	if err == nil {
		err = t.handoff.Discard(ctx, extension)
	}
	if err == nil {
		return nil
	}
	return errors.Join(err, journal.rollback(context.WithoutCancel(ctx)))
}
