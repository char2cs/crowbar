package undolog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type storageJournalKey struct{}

func With(
	ctx context.Context,
	held Journal,
) (
	inside context.Context,
) {
	return context.WithValue(ctx, storageJournalKey{}, held)
}

func For(
	ctx context.Context,
	extension domain.ExtensionID,
) (
	held Journal,
	inside bool,
) {
	current, inside := ctx.Value(storageJournalKey{}).(*journal)
	if !inside || current.extension != extension {
		return nil, false
	}
	return current, true
}
