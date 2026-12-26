package boot

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/health"
)

type appEngine struct {
	address string
	monitor health.Health
	timeout time.Duration
	stop    func(ctx context.Context) error
	pid     int
}

func (e *appEngine) Address() string {
	return e.address
}

func (e *appEngine) PID() int {
	return e.pid
}

func (e *appEngine) WaitHealthy(
	ctx context.Context,
) (
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()
	if err = e.monitor.Wait(ctx); err != nil {
		return fmt.Errorf("wait for the app's engine: %w", err)
	}
	if e.pid, err = e.monitor.DaemonPID(ctx); err != nil {
		return fmt.Errorf("wait for the app's engine: %w", err)
	}
	return nil
}

func (e *appEngine) Stop(
	ctx context.Context,
) error {
	return e.stop(ctx)
}
