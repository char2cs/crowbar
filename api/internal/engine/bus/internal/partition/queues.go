package partition

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

type queues[E any] struct {
	gauge  *signal.Gauge
	mu     sync.Mutex
	closed bool
	queued map[Key][]E
	starts []Key
	ready  chan struct{}
}

func newQueues[E any](
	gauge *signal.Gauge,
) *queues[E] {
	return &queues[E]{
		gauge:  gauge,
		queued: make(map[Key][]E),
		ready:  make(chan struct{}, 1),
	}
}

func (q *queues[E]) add(
	key Key,
	event E,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	q.gauge.Begin()
	pending, active := q.queued[key]
	q.queued[key] = append(pending, event)
	if active {
		return
	}
	q.starts = append(q.starts, key)
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

func (q *queues[E]) nextStart() (
	key Key,
	ok bool,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.starts) == 0 {
		return Key{}, false
	}
	key = q.starts[0]
	q.starts = q.starts[1:]
	return key, true
}

func (q *queues[E]) take(
	key Key,
) (
	event E,
	ok bool,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	pending := q.queued[key]
	if len(pending) == 0 {
		delete(q.queued, key)
		return event, false
	}
	q.queued[key] = pending[1:]
	return pending[0], true
}

func (q *queues[E]) discard() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	dropped := 0
	for key, pending := range q.queued {
		dropped += len(pending)
		delete(q.queued, key)
	}
	q.starts = nil
	q.gauge.End(dropped)
}
