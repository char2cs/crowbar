package fanout

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fault"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

type Subscriber struct {
	filter   Filter
	capacity int
	gauge    *signal.Gauge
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
	gauge *signal.Gauge,
	release func(),
) *Subscriber {
	return &Subscriber{
		filter:   filter,
		capacity: capacity,
		gauge:    gauge,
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
		s.mu.Lock()
		defer s.mu.Unlock()
		s.gauge.End(len(s.queue))
		s.queue = nil
	})
}

func (s *Subscriber) Settled() {
	s.gauge.End(1)
}

func (s *Subscriber) offer(
	event Event,
) {
	if !s.filter(event) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case <-s.done:
		return
	default:
	}
	if s.resync {
		return
	}
	if len(s.queue) >= s.capacity {
		s.gauge.End(len(s.queue))
		s.queue = nil
		s.resync = true
		s.wake()
		return
	}
	s.gauge.Begin()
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
		return Event{}, false, fault.ErrClosed
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.resync {
		s.resync = false
		return Event{}, false, fault.ErrResync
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
