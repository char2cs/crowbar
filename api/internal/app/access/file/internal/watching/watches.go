package watching

import (
	"sync"
)

type Watches interface {
	Add(
		entry Watch,
	)
	Remove(
		key string,
	)
}

type watches struct {
	mu   sync.Mutex
	open map[string]Watch
}

func NewWatches() Watches {
	return &watches{open: make(map[string]Watch)}
}

func (w *watches) Add(
	entry Watch,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.open[entry.Key] = entry
}

func (w *watches) Remove(
	key string,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.open, key)
}
