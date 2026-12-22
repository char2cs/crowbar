package signal

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Queue struct {
	gauge  *Gauge
	mu     sync.Mutex
	order  []*Signal
	latest map[[3]string]*Signal
	ready  chan struct{}
	closed bool
}

func NewQueue(
	gauge *Gauge,
) *Queue {
	return &Queue{
		gauge:  gauge,
		latest: make(map[[3]string]*Signal),
		ready:  make(chan struct{}, 1),
	}
}

func (q *Queue) Push(
	s Signal,
) {
	k := targetOf(s)
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	defer q.wake()
	held, queued := q.latest[k]
	if queued && coalesces(s) {
		*held = s
		return
	}
	q.gauge.Begin()
	q.order = append(q.order, &s)
	if coalesces(s) {
		q.latest[k] = &s
	}
}

func (q *Queue) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.gauge.End(len(q.order))
	q.order = nil
	q.latest = make(map[[3]string]*Signal)
}

func (q *Queue) Next(
	ctx context.Context,
) (
	Signal,
	error,
) {
	for {
		if s, ok := q.pop(); ok {
			return s, nil
		}
		select {
		case <-ctx.Done():
			return Signal{}, fmt.Errorf("signal: next: %w", ctx.Err())
		case <-q.ready:
		}
	}
}

func (q *Queue) pop() (
	Signal,
	bool,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.order) == 0 {
		return Signal{}, false
	}
	head := q.order[0]
	q.order[0] = nil
	q.order = q.order[1:]
	if k := targetOf(*head); q.latest[k] == head {
		delete(q.latest, k)
	}
	if len(q.order) > 0 {
		q.wake()
	}
	return *head, true
}

func coalesces(
	s Signal,
) bool {
	return s.Kind != string(event.FsChanged) || len(s.Payload) == 0
}

func targetOf(
	s Signal,
) [3]string {
	return [3]string{s.Kind, s.Space, s.Target}
}

func (q *Queue) wake() {
	select {
	case q.ready <- struct{}{}:
	default:
	}
}
