package pool

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const deactivateExport = "deactivate"

func (p *Pool) watch(
	ctx context.Context,
	m *member,
	stop <-chan struct{},
) {
	defer p.watchers.Done()
	for p.elapsed(stop) {
		if p.unload(ctx, m, stop) {
			return
		}
	}
}

func (p *Pool) elapsed(
	stop <-chan struct{},
) (
	ok bool,
) {
	select {
	case <-stop:
		return false
	case <-p.clock.After(ceiling.IdleUnload):
		return true
	}
}

func (p *Pool) unload(
	ctx context.Context,
	m *member,
	stop <-chan struct{},
) (
	done bool,
) {
	p.mu.Lock()
	select {
	case <-stop:
		p.mu.Unlock()
		return true
	default:
	}
	if m.instance.Usage().Held {
		p.mu.Unlock()
		return false
	}
	m.busy = true
	p.lanes[m.lane].remove(m)
	p.wake()
	p.mu.Unlock()
	if _, err := m.instance.Call(ctx, deactivateExport); err != nil {
		p.reporter.Report(ctx, err)
	}
	p.dispose(ctx, m)
	return true
}
