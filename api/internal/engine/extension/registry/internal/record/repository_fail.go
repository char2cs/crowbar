package record

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

func (r *Repository) Fail(
	ctx context.Context,
	id extension.ID,
	reason string,
) error {
	return r.atomically(ctx, id, func(
		tx port.StoreTx[Record, extension.ID],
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
