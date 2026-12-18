package record

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

func (r *Repository) IdentifyAll(
	ctx context.Context,
) error {
	err := r.writes.Atomically(ctx, func(
		tx store.StoreTx[Record, domain.ExtensionID],
	) error {
		return r.identifyEach(ctx, tx)
	})
	if err != nil {
		return fmt.Errorf("record: identify: %w", err)
	}
	return nil
}

func (r *Repository) identifyEach(
	ctx context.Context,
	tx store.StoreTx[Record, domain.ExtensionID],
) error {
	all, err := tx.FindAll(ctx)
	if err != nil {
		return err
	}
	for _, held := range all {
		if err = r.identify(ctx, tx, held); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) identify(
	ctx context.Context,
	tx store.StoreTx[Record, domain.ExtensionID],
	held Record,
) error {
	if held.InstallID != "" || !held.hasRelease() {
		return nil
	}
	return r.write(ctx, tx, held)
}
