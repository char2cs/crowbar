package reconcile

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (r *Reconcile) settleRemovedFolder(
	ctx context.Context,
	fact event.Fact,
) error {
	return errors.Join(
		r.dropDecorations(ctx, fact.Space, folderKind, fact.Target),
		r.reapFolderTerminals(ctx, fact.Target),
	)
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
