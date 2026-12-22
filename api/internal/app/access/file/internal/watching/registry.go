package watching

import (
	"sync"
)

type registry struct {
	mu   sync.Mutex
	open map[string]Watch
}

func NewWatches() Watches {
	return &registry{open: make(map[string]Watch)}
}

func (r *registry) Add(
	entry Watch,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.open[entry.Key] = entry
}

func (r *registry) Remove(
	key string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.open, key)
}
