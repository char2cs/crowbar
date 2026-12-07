package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type hostHealth struct {
	host *fault.Host
}

func (h hostHealth) WaitHealthy(
	ctx context.Context,
) error {
	current, err := h.host.Current()
	if err != nil {
		return fmt.Errorf("wait healthy: %w", err)
	}
	return current.WaitHealthy(ctx)
}
