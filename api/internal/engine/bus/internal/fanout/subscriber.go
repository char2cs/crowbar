package fanout

import (
	"context"
	"fmt"
	"sync"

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
	held   []Event
	heldAt map[[3]string]int
	due    []Event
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
		heldAt:   make(map[[3]string]int),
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
		s.gauge.End(len(s.queue) + len(s.held) + len(s.due))
		s.queue, s.held, s.due = nil, nil, nil
		clear(s.heldAt)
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
		s.keep(event)
		return
	}
	if len(s.queue) >= s.capacity {
		s.fallBehind()
		s.keep(event)
		return
	}
	s.gauge.Begin()
	s.queue = append(s.queue, event)
	s.wake()
}

func (s *Subscriber) fallBehind() {
	queued := s.queue
	s.queue = nil
	s.resync = true
	for _, event := range queued {
		s.keep(event)
	}
	s.gauge.End(len(queued))
	s.wake()
}

func (s *Subscriber) keep(
	event Event,
) {
	if event.Seq != 0 {
		return
	}
	key := [3]string{event.Name, event.Space, event.Target}
	if at, found := s.heldAt[key]; found {
		event.Merged = true
		s.held[at] = event
		return
	}
	s.gauge.Begin()
	s.heldAt[key] = len(s.held)
	s.held = append(s.held, event)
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
	if len(s.due) > 0 {
		return pop(&s.due), true, nil
	}
	if s.resync {
		s.resync = false
		s.due, s.held = s.held, nil
		clear(s.heldAt)
		return Event{}, false, ErrResync
	}
	if len(s.queue) == 0 {
		return Event{}, false, nil
	}
	event = pop(&s.queue)
	if len(s.queue) > 0 {
		s.wake()
	}
	return event, true, nil
}

func pop(
	events *[]Event,
) (
	head Event,
) {
	head = (*events)[0]
	(*events)[0] = Event{}
	*events = (*events)[1:]
	return head
}

func (s *Subscriber) wake() {
	select {
	case s.ready <- struct{}{}:
	default:
	}
}
