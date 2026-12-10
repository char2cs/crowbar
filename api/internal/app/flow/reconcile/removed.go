package reconcile

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (r *Reconcile) settleRemovedFolder(
	ctx context.Context,
	fact event.Fact,
) error {
	for _, thread := range r.deleted.take(fact.Target) {
		r.terminals.KillForThread(ctx, thread)
	}
	return r.dropDecorations(ctx, fact.Space, folderKind, fact.Target)
}

func (r *Reconcile) settleClosedSpace(
	ctx context.Context,
	fact event.Fact,
) error {
	if err := r.decorations.CloseSpace(ctx, fact.Target); err != nil {
		return fmt.Errorf("reconcile: close space %s: %w", fact.Target, err)
	}
	return nil
}
