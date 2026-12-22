package hub

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type scopedPusher struct {
	alive  context.Context
	shared *sync.Mutex
	out    join.Pusher
}

func newScopedPusher(
	alive context.Context,
	shared *sync.Mutex,
	out join.Pusher,
) join.Pusher {
	return &scopedPusher{alive: alive, shared: shared, out: out}
}

func (p *scopedPusher) Push(
	f wire.Frame,
) (
	accepted bool,
) {
	p.shared.Lock()
	defer p.shared.Unlock()
	if p.alive.Err() != nil {
		return true
	}
	return p.out.Push(f)
}

func (p *scopedPusher) PushLive(
	f wire.Frame,
) (
	accepted bool,
) {
	p.shared.Lock()
	defer p.shared.Unlock()
	if p.alive.Err() != nil {
		return true
	}
	return p.out.PushLive(f)
}
