package idle

import (
	"context"
	"fmt"
	"sync"
)

type Gauge struct {
	mu      sync.Mutex
	open    int
	total   int64
	drained chan struct{}
}

func NewGauge() *Gauge {
	return &Gauge{}
}

func (g *Gauge) Begin() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.open == 0 {
		g.drained = make(chan struct{})
	}
	g.open++
	g.total++
}

func (g *Gauge) End(
	units int,
) {
	if units <= 0 {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.open = max(g.open-units, 0)
	if g.open == 0 && g.drained != nil {
		close(g.drained)
		g.drained = nil
	}
}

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
