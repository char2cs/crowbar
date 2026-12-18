package record

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

func (r *Repository) Fail(
	ctx context.Context,
	id domain.ExtensionID,
	reason string,
) error {
	return r.atomically(ctx, id, func(
		tx store.StoreTx[Record, domain.ExtensionID],
	) error {
		found, err := tx.FindByKey(ctx, id)
		if err != nil {
			return err
		}
		if found != nil && found.hasRelease() {
			return nil
		}
		return r.write(ctx, tx, Failed(id, reason))
	})
}
