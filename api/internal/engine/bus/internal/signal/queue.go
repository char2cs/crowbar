package signal

import (
	"context"
	"fmt"
	"sync"
)

type Queue struct {
	mu      sync.Mutex
	order   [][3]string
	pending map[[3]string]Signal
	ready   chan struct{}
	closed  bool
}

func NewQueue() *Queue {
	return &Queue{
		pending: make(map[[3]string]Signal),
		ready:   make(chan struct{}, 1),
	}
}

func (q *Queue) Push(
	s Signal,
) bool {
	k := targetOf(s)
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return false
	}
	_, queued := q.pending[k]
	if !queued {
		q.order = append(q.order, k)
	}
	q.pending[k] = s
	q.wake()
	return !queued
}

func (q *Queue) Close() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	n := len(q.order)
	q.order = nil
	q.pending = make(map[[3]string]Signal)
	return n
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
	k := q.order[0]
	q.order = q.order[1:]
	s := q.pending[k]
	delete(q.pending, k)
	if len(q.order) > 0 {
		q.wake()
	}
	return s, true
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
