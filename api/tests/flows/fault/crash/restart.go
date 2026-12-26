package crash

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

type Restart struct {
	host *boot.Host
}

func NewRestart(
	host *boot.Host,
) Restart {
	return Restart{host: host}
}

func (r Restart) Inject(
	ctx context.Context,
	_ string,
) error {
	return r.host.Reboot(ctx)
}
