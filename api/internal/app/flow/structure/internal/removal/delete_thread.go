package removal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
)

func (d *deletion) Thread(
	ctx context.Context,
	req request.Delete,
) (
	deleted []string,
	err error,
) {
	err = d.recorded(ctx, threadSpec(req), func() error {
		deleted, err = d.remover.Delete(ctx, req.ID)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("structure: delete thread %s: %w", req.ID, err)
	}
	return deleted, nil
}
