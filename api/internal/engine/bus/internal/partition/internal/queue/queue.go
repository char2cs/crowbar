package queue

import (
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

type Queue[K comparable, E any] struct {
	gauge  *signal.Gauge
	mu     sync.Mutex
	closed bool
	queued map[K][]entry[E]
	starts []K
	ready  chan struct{}
}

type entry[E any] struct {
	event       E
	replaceable bool
}

func New[K comparable, E any](
	gauge *signal.Gauge,
) *Queue[K, E] {
	return &Queue[K, E]{
		gauge:  gauge,
		queued: make(map[K][]entry[E]),
		ready:  make(chan struct{}, 1),
	}
}

func (q *Queue[K, E]) Add(
	key K,
	event E,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	q.push(key, entry[E]{event: event})
}

func (q *Queue[K, E]) AddReplaceable(
	key K,
	event E,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	pending := q.queued[key]
	held := slices.IndexFunc(pending, func(queued entry[E]) bool { return queued.replaceable })
	if held >= 0 {
		pending[held].event = event
		return
	}
	q.push(key, entry[E]{event: event, replaceable: true})
}

func (q *Queue[K, E]) push(
	key K,
	added entry[E],
) {
	q.gauge.Begin()
	pending, active := q.queued[key]
	q.queued[key] = append(pending, added)
	if active {
		return
	}
	q.starts = append(q.starts, key)
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

func (q *Queue[K, E]) NextStart() (
	key K,
	ok bool,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.starts) == 0 {
		return key, false
	}
	key = q.starts[0]
	q.starts = q.starts[1:]
	return key, true
}

func (q *Queue[K, E]) Take(
	key K,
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
	return pending[0].event, true
}

func (q *Queue[K, E]) Discard() {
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

func (q *Queue[K, E]) Ready() <-chan struct{} {
	return q.ready
}
