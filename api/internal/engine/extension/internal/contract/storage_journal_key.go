package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type storageJournalKey struct{}

func withJournal(
	ctx context.Context,
	journal *storageJournal,
) (
	inside context.Context,
) {
	return context.WithValue(ctx, storageJournalKey{}, journal)
}

func journalFor(
	ctx context.Context,
	extension extension.ID,
) (
	journal *storageJournal,
	inside bool,
) {
	journal, inside = ctx.Value(storageJournalKey{}).(*storageJournal)
	if !inside || journal.extension != extension {
		return nil, false
	}
	return journal, true
}
