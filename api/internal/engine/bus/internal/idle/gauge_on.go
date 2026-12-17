//go:build testhooks

package idle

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
	for {
		g.mu.Lock()
		drained := g.drained
		g.mu.Unlock()
		if drained == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("idle: wait: %w", ctx.Err())
		case <-drained:
		}
	}
}
