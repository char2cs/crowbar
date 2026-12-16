package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type reopenAfter struct {
	restart fault.Handler
	link    Link
}

func (r *reopenAfter) Inject(
	ctx context.Context,
	on string,
) error {
	if err := r.restart.Inject(ctx, on); err != nil {
		return fmt.Errorf("inject fault: %w", err)
	}
	if err := r.link.Reopen(ctx); err != nil {
		return fmt.Errorf("inject fault: reopen: %w", err)
	}
	return nil
}
