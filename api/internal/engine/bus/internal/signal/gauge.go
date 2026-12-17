package signal

import "sync"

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
