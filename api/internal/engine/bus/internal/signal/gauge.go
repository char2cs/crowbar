package signal

import "sync"

type Gauge struct {
	mu      sync.Mutex
	open    int
	parked  int
	total   int64
	drained latch
	rested  latch
}

func NewGauge() *Gauge {
	return &Gauge{}
}

func (g *Gauge) Begin() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.open++
	g.total++
	g.settle()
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
	g.settle()
}

func (g *Gauge) Park(
	units int,
) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.parked += units
	g.settle()
}

func (g *Gauge) settle() {
	g.drained.hold()
	g.rested.hold()
	if g.open == 0 {
		g.drained.release()
	}
	if g.open <= g.parked {
		g.rested.release()
	}
}
