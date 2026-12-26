package channel

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
)

type ReopenAfter struct {
	Fault   fault.Handler
	Streams endpoint.Streams
}

func (r *ReopenAfter) Inject(
	ctx context.Context,
	on string,
) error {
	if err := r.Fault.Inject(ctx, on); err != nil {
		return fmt.Errorf("inject fault: %w", err)
	}
	if err := r.Streams.Reopen(ctx); err != nil {
		return fmt.Errorf("inject fault: reopen: %w", err)
	}
	return nil
}
