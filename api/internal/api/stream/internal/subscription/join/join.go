package join

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Join struct {
	scope string
	out   Pusher

	mu     sync.Mutex
	held   []topic.Delta
	cursor topic.Cursor
	open   bool
	failed bool
	gone   bool
}

func NewJoin(
	scope subscription.Scope,
	out Pusher,
) *Join {
	return &Join{scope: scope.String(), out: out}
}

func (j *Join) Offer(
	d topic.Delta,
) (
	accepted bool,
) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.gone {
		return true
	}
	if j.failed {
		return false
	}
	if j.open {
		return j.forward(d)
	}
	if len(j.held) >= wire.QueueSize {
		j.fail()
		return false
	}
	j.held = append(j.held, d)
	return true
}

func (j *Join) Complete(
	snap topic.Snapshot,
) (
	completed bool,
) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.gone {
		return true
	}
	if j.failed {
		return false
	}
	if !j.send(snap) {
		j.fail()
		return false
	}
	j.cursor = snap.Cursor
	j.open = true
	for _, d := range j.held {
		if !j.forward(d) {
			j.fail()
			return false
		}
	}
	j.held = nil
	return true
}

func (j *Join) Discard() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.gone = true
	j.held = nil
}

func (j *Join) send(
	snap topic.Snapshot,
) (
	sent bool,
) {
	for _, f := range snap.Frames {
		f.Scope = j.scope
		if !j.out.Push(f) {
			return false
		}
	}
	return j.out.Push(wire.Synced(j.scope, snap.Unread...))
}

func (j *Join) forward(
	d topic.Delta,
) (
	accepted bool,
) {
	if d.Seq > 0 && j.cursor.Covers(d.Source, d.Seq) {
		return true
	}
	f := d.Frame
	f.Scope = j.scope
	return j.out.PushLive(f)
}

func (j *Join) fail() {
	j.failed = true
	j.held = nil
}
