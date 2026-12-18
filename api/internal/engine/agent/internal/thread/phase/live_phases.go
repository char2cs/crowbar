package phase

import (
	"context"
	"sync"
)

type Phases struct {
	byThread  sync.Map
	snapshots Snapshots
}

func NewPhases(
	snapshots Snapshots,
) *Phases {
	return &Phases{snapshots: snapshots}
}

func (p *Phases) Of(
	threadID string,
) Phase {
	stored, ok := p.byThread.Load(threadID)
	if !ok {
		return ""
	}
	phase, _ := stored.(Phase)
	return phase
}

func (p *Phases) Enter(
	ctx context.Context,
	threadID string,
	phase Phase,
) (
	leave func(),
) {
	p.byThread.Store(threadID, phase)
	p.snapshots.Touch(ctx, threadID)
	return func() {
		p.byThread.Delete(threadID)
		p.snapshots.Touch(context.WithoutCancel(ctx), threadID)
	}
}
