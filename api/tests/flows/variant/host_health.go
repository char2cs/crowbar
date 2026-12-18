package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

type hostHealth struct {
	host *boot.Host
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
