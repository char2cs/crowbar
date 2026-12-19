package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type eventAtomic struct {
	base store.Atomic[RevisionRecord, string]
}

func (a eventAtomic) Atomically(
	ctx context.Context,
	fn func(native any) error,
) error {
	err := a.base.Atomically(ctx, func(tx store.Tx[RevisionRecord, string]) error {
		return fn(tx.Native())
	})
	if err != nil {
		return fmt.Errorf("extension: emit atomically: %w", err)
	}
	return nil
}
