package undolog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type storageJournalKey struct{}

func With(
	ctx context.Context,
	journal *Journal,
) (
	inside context.Context,
) {
	return context.WithValue(ctx, storageJournalKey{}, journal)
}

func For(
	ctx context.Context,
	extension domain.ExtensionID,
) (
	journal *Journal,
	inside bool,
) {
	journal, inside = ctx.Value(storageJournalKey{}).(*Journal)
	if !inside || journal.extension != extension {
		return nil, false
	}
	return journal, true
}
