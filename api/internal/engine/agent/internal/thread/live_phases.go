package thread

import (
	"context"
	"sync"
)

type LivePhases struct {
	byThread  sync.Map
	snapshots LiveSnapshots
}

func NewLivePhases(
	snapshots LiveSnapshots,
) *LivePhases {
	return &LivePhases{snapshots: snapshots}
}

func (p *LivePhases) Of(
	threadID string,
) LivePhase {
	stored, ok := p.byThread.Load(threadID)
	if !ok {
		return ""
	}
	phase, _ := stored.(LivePhase)
	return phase
}

func (p *LivePhases) Enter(
	ctx context.Context,
	threadID string,
	phase LivePhase,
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
