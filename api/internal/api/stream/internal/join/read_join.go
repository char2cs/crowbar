package join

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Join interface {
	Offer(d read.Delta) (accepted bool)
	Complete(snap read.Snapshot) (completed bool)
}

type joined struct {
	scope string
	out   Pusher

	mu     sync.Mutex
	held   []read.Delta
	cursor read.Cursor
	open   bool
	failed bool
}

func NewJoin(
	scope scope.Scope,
	out Pusher,
) Join {
	return &joined{scope: scope.String(), out: out}
}

func (j *joined) Offer(
	d read.Delta,
) (
	accepted bool,
) {
	j.mu.Lock()
	defer j.mu.Unlock()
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

func (j *joined) Complete(
	snap read.Snapshot,
) (
	completed bool,
) {
	j.mu.Lock()
	defer j.mu.Unlock()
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

func (j *joined) send(
	snap read.Snapshot,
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

func (j *joined) forward(
	d read.Delta,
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

func (j *joined) fail() {
	j.failed = true
	j.held = nil
}
