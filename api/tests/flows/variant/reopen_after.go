package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type reopenAfter struct {
	fault   fault.Handler
	streams Streams
}

func (r *reopenAfter) Inject(
	ctx context.Context,
	on string,
) error {
	if err := r.fault.Inject(ctx, on); err != nil {
		return fmt.Errorf("inject fault: %w", err)
	}
	if err := r.streams.Reopen(ctx); err != nil {
		return fmt.Errorf("inject fault: reopen: %w", err)
	}
	return nil
}
