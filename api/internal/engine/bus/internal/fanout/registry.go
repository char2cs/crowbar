package fanout

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fault"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

type Registry struct {
	gauge       *signal.Gauge
	mu          sync.RWMutex
	subscribers map[*Subscriber]struct{}
}

func NewRegistry(
	gauge *signal.Gauge,
) *Registry {
	return &Registry{gauge: gauge, subscribers: make(map[*Subscriber]struct{})}
}

func (r *Registry) Subscribe(
	filter Filter,
	capacity int,
) (
	subscriber *Subscriber,
	err error,
) {
	if filter == nil {
		return nil, fault.ErrNoFilter
	}
	if capacity < 1 {
		return nil, fault.ErrCapacity
	}
	subscriber = newSubscriber(filter, capacity, r.gauge, func() { r.remove(subscriber) })
	r.mu.Lock()
	defer r.mu.Unlock()
	r.subscribers[subscriber] = struct{}{}
	return subscriber, nil
}

func (r *Registry) Publish(
	event Event,
) {
	r.mu.RLock()
	targets := make([]*Subscriber, 0, len(r.subscribers))
	for s := range r.subscribers {
		targets = append(targets, s)
	}
	r.mu.RUnlock()
	for _, s := range targets {
		s.offer(event)
	}
}

func (r *Registry) remove(
	subscriber *Subscriber,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.subscribers, subscriber)
}
