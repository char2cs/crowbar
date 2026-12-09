package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type linkRestart struct {
	restart fault.Handler
	link    Link
}

func (r *linkRestart) Inject(
	ctx context.Context,
	on string,
) error {
	if err := r.restart.Inject(ctx, on); err != nil {
		return fmt.Errorf("restart engine: %w", err)
	}
	if err := r.link.Reopen(ctx); err != nil {
		return fmt.Errorf("restart engine: reopen: %w", err)
	}
	return nil
}
