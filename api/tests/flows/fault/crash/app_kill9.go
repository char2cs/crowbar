package crash

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

type AppKill9 struct {
	host *boot.Host
	kill boot.KillFunc
}

func NewAppKill9(
	host *boot.Host,
	kill boot.KillFunc,
) AppKill9 {
	return AppKill9{host: host, kill: kill}
}

func (k AppKill9) Inject(
	ctx context.Context,
	on string,
) error {
	victim, err := k.host.Current()
	if err != nil {
		return fmt.Errorf("kill9 of the app's daemon at %q: %w", on, err)
	}
	old := victim.PID()
	if err = k.kill(old); err != nil {
		return fmt.Errorf("kill9 of the app's daemon at %q: %w", on, err)
	}
	for {
		if err = victim.WaitHealthy(ctx); err != nil {
			return fmt.Errorf("kill9 of the app's daemon at %q: its successor: %w", on, err)
		}
		if victim.PID() != old {
			return nil
		}
	}
}
