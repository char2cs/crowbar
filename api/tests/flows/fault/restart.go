package fault

import "context"

type Restart struct {
	host *Host
}

func NewRestart(
	host *Host,
) Restart {
	return Restart{host: host}
}

func (r Restart) Inject(
	ctx context.Context,
	_ string,
) error {
	return r.host.Reboot(ctx)
}
