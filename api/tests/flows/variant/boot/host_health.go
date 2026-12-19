package boot

import (
	"context"
	"fmt"

	domainboot "github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

type HostHealth struct {
	Host *domainboot.Host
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
