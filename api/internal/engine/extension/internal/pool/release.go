package pool

import "context"

func (p *Pool) release(
	ctx context.Context,
	m *member,
) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		p.dispose(ctx, m)
		return
	}
	if w := p.lanes[m.lane].popWaiter(); w != nil {
		w.ready <- m
		p.mu.Unlock()
		return
	}
	m.busy = false
	m.parked = make(chan struct{})
	stop := m.parked
	p.watchers.Add(1)
	p.mu.Unlock()
	go p.watch(context.WithoutCancel(ctx), m, stop)
}

func (p *Pool) discard(
	ctx context.Context,
	m *member,
) {
	p.forget(m)
	p.dispose(ctx, m)
}

func (p *Pool) forget(
	m *member,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lanes[m.lane].remove(m)
	p.wake()
}

func (p *Pool) wake() {
	for i := range p.lanes {
		if w := p.lanes[i].popWaiter(); w != nil {
			w.ready <- nil
		}
	}
}

func (p *Pool) dispose(
	ctx context.Context,
	m *member,
) {
	if m.instance == nil {
		return
	}
	if err := m.instance.Close(ctx); err != nil {
		p.reporter.Report(ctx, err)
	}
}
