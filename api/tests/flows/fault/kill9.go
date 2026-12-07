package fault

import (
	"context"
	"fmt"
	"time"
)

type Kill9 struct {
	host   *Host
	source EventSource
	kill   KillFunc
	wait   time.Duration
}

func NewKill9(
	host *Host,
	source EventSource,
	kill KillFunc,
	wait time.Duration,
) Kill9 {
	return Kill9{host: host, source: source, kill: kill, wait: wait}
}

func (k Kill9) Inject(
	ctx context.Context,
	on string,
) error {
	victim, err := k.host.Current()
	if err != nil {
		return fmt.Errorf("kill9 at %q: %w", on, err)
	}
	if err = k.await(ctx, on); err != nil {
		return err
	}
	if err = k.kill(victim.PID()); err != nil {
		return fmt.Errorf("kill9 at %q: %w", on, err)
	}
	if err = expectKilled(victim.Stop(ctx)); err != nil {
		return fmt.Errorf("kill9 at %q: reap: %w", on, err)
	}
	return nil
}

func (k Kill9) await(
	ctx context.Context,
	on string,
) error {
	if on == "" {
		return nil
	}
	if _, err := k.source.ReadUntil(ctx, on, time.Now().Add(k.wait)); err != nil {
		return fmt.Errorf("kill9 at %q: %w", on, err)
	}
	return nil
}
