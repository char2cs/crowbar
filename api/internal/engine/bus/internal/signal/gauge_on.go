//go:build testhooks

package signal

import (
	"context"
	"fmt"
)

func (g *Gauge) Total() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.total
}

func (g *Gauge) Wait(
	ctx context.Context,
) error {
	return g.await(ctx, &g.drained)
}

func (g *Gauge) Rest(
	ctx context.Context,
) error {
	return g.await(ctx, &g.rested)
}

func (g *Gauge) await(
	ctx context.Context,
	watched *latch,
) error {
	for {
		g.mu.Lock()
		released := watched.released
		g.mu.Unlock()
		if released == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("signal: wait: %w", ctx.Err())
		case <-released:
		}
	}
}
