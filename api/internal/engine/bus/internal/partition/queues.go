package partition

import "sync"

type queues[E any] struct {
	mu     sync.Mutex
	queued map[Key][]E
	starts []Key
	ready  chan struct{}
}

func newQueues[E any]() *queues[E] {
	return &queues[E]{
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
