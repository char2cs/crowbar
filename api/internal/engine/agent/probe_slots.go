package agent

import (
	"context"
	"sync"
)

const maxProbeProcesses = 4

type probeSlots struct {
	slots chan struct{}
}

func newProbeSlots() *probeSlots {
	return &probeSlots{slots: make(chan struct{}, maxProbeProcesses)}
}

func (p *probeSlots) Acquire(
	ctx context.Context,
) (
	release func(),
	err error,
) {
	select {
	case p.slots <- struct{}{}:
		return p.releaser(), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *probeSlots) releaser() func() {
	var once sync.Once
	return func() { once.Do(p.free) }
}

func (p *probeSlots) free() {
	<-p.slots
}
