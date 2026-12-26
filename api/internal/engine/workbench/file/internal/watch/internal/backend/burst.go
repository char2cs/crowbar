package backend

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

const debounceDuration = 100 * time.Millisecond

type Burst struct {
	timer *time.Timer
	ops   map[string]stream.Op
	order []string
}

func NewBurst() *Burst {
	timer := time.NewTimer(debounceDuration)
	if !timer.Stop() {
		<-timer.C
	}
	return &Burst{timer: timer, ops: make(map[string]stream.Op)}
}

func (b *Burst) Add(
	name string,
	o stream.Op,
) {
	if _, seen := b.ops[name]; !seen {
		b.order = append(b.order, name)
	}
	b.ops[name] |= o
	b.timer.Reset(debounceDuration)
}

func (b *Burst) Ready() <-chan time.Time {
	return b.timer.C
}

func (b *Burst) Take() (events []stream.Event) {
	events = make([]stream.Event, 0, len(b.order))
	for _, name := range b.order {
		events = append(events, stream.Event{Name: name, Op: b.ops[name]})
	}
	clear(b.ops)
	b.order = b.order[:0]
	return events
}

func (b *Burst) Stop() {
	b.timer.Stop()
}
