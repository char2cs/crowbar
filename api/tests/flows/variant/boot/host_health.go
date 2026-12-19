package boot

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

type HostHealth struct {
	Host *fault.Host
}

func (h HostHealth) WaitHealthy(
	ctx context.Context,
) error {
	current, err := h.Host.Current()
	if err != nil {
		return fmt.Errorf("wait healthy: %w", err)
	}
	return current.WaitHealthy(ctx)
}
