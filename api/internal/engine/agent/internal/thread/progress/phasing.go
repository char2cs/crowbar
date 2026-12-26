package progress

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type phasing struct {
	byThread  sync.Map
	snapshots Snapshots
}

func NewPhases(
	snapshots Snapshots,
) Phases {
	return &phasing{snapshots: snapshots}
}

func (p *phasing) Of(
	threadID string,
) model.Phase {
	stored, ok := p.byThread.Load(threadID)
	if !ok {
		return ""
	}
	phase, _ := stored.(model.Phase)
	return phase
}

func (p *phasing) Enter(
	ctx context.Context,
	threadID string,
	phase model.Phase,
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
