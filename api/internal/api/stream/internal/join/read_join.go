package join

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type ReadJoin struct {
	scope string
	out   ReadPusher

	mu     sync.Mutex
	held   []read.ReadDelta
	cursor read.ReadCursor
	open   bool
	failed bool
}

func NewReadJoin(
	scope scope.Scope,
	out ReadPusher,
) *ReadJoin {
	return &ReadJoin{scope: scope.String(), out: out}
}

func (j *ReadJoin) Offer(
	d read.ReadDelta,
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
	if len(j.held) >= event.QueueSize {
		j.fail()
		return false
	}
	j.held = append(j.held, d)
	return true
}

func (j *ReadJoin) Complete(
	snap read.ReadSnapshot,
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

func (j *ReadJoin) send(
	snap read.ReadSnapshot,
) (
	sent bool,
) {
	for _, f := range snap.Frames {
		f.Scope = j.scope
		if !j.out.Push(f) {
			return false
		}
	}
	return j.out.Push(event.Synced(j.scope, snap.Unread...))
}

func (j *ReadJoin) forward(
	d read.ReadDelta,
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

func (j *ReadJoin) fail() {
	j.failed = true
	j.held = nil
}
