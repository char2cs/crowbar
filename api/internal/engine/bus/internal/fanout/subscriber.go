package fanout

import (
	"context"
	"fmt"
	"sync"
)

type Subscriber struct {
	filter   Filter
	capacity int
	release  func()
	ready    chan struct{}
	done     chan struct{}
	once     sync.Once

	mu     sync.Mutex
	queue  []Event
	resync bool
}

func newSubscriber(
	filter Filter,
	capacity int,
	release func(),
) *Subscriber {
	return &Subscriber{
		filter:   filter,
		capacity: capacity,
		release:  release,
		ready:    make(chan struct{}, 1),
		done:     make(chan struct{}),
	}
}

func (s *Subscriber) Next(
	ctx context.Context,
) (
	event Event,
	err error,
) {
	for {
		event, ok, err := s.take()
		if ok || err != nil {
			return event, err
		}
		select {
		case <-ctx.Done():
			return Event{}, fmt.Errorf("fanout: next: %w", ctx.Err())
		case <-s.done:
		case <-s.ready:
		}
	}
}

func (s *Subscriber) Close() {
	s.once.Do(func() {
		close(s.done)
		s.release()
	})
}

func (s *Subscriber) offer(
	event Event,
) {
	if !s.filter(event) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.resync {
		return
	}
	if len(s.queue) >= s.capacity {
		s.queue = nil
		s.resync = true
		s.wake()
		return
	}
	s.queue = append(s.queue, event)
	s.wake()
}

func (s *Subscriber) take() (
	event Event,
	ok bool,
	err error,
) {
	select {
	case <-s.done:
		return Event{}, false, ErrClosed
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.resync {
		s.resync = false
		return Event{}, false, ErrResync
	}
	if len(s.queue) == 0 {
		return Event{}, false, nil
	}
	event = s.queue[0]
	s.queue[0] = Event{}
	s.queue = s.queue[1:]
	if len(s.queue) > 0 {
		s.wake()
	}
	return event, true, nil
}

func (s *Subscriber) wake() {
	select {
	case s.ready <- struct{}{}:
	default:
	}
}
