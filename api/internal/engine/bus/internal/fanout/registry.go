package fanout

import "sync"

type Registry struct {
	mu          sync.RWMutex
	subscribers map[*Subscriber]struct{}
}

func NewRegistry() *Registry {
	return &Registry{subscribers: make(map[*Subscriber]struct{})}
}

func (r *Registry) Subscribe(
	filter Filter,
	capacity int,
) (
	subscriber *Subscriber,
	err error,
) {
	if filter == nil {
		return nil, ErrNoFilter
	}
	if capacity < 1 {
		return nil, ErrCapacity
	}
	subscriber = newSubscriber(filter, capacity, func() { r.remove(subscriber) })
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
