package partition

import "sync"

type lanes[E any] struct {
	mu     sync.Mutex
	queued map[Key][]E
	starts []Key
	ready  chan struct{}
}

func newLanes[E any]() *lanes[E] {
	return &lanes[E]{
		queued: make(map[Key][]E),
		ready:  make(chan struct{}, 1),
	}
}

func (l *lanes[E]) add(
	key Key,
	event E,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	pending, active := l.queued[key]
	l.queued[key] = append(pending, event)
	if active {
		return
	}
	l.starts = append(l.starts, key)
	select {
	case l.ready <- struct{}{}:
	default:
	}
}

func (l *lanes[E]) nextStart() (
	key Key,
	ok bool,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.starts) == 0 {
		return Key{}, false
	}
	key = l.starts[0]
	l.starts = l.starts[1:]
	return key, true
}

func (l *lanes[E]) take(
	key Key,
) (
	event E,
	ok bool,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	pending := l.queued[key]
	if len(pending) == 0 {
		delete(l.queued, key)
		return event, false
	}
	l.queued[key] = pending[1:]
	return pending[0], true
}
