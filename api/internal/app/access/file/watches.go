package file

import (
	"maps"
	"slices"
	"sync"
)

type watches struct {
	mu   sync.Mutex
	open map[string]watch
}

func newWatches() *watches {
	return &watches{open: make(map[string]watch)}
}

func (w *watches) add(
	entry watch,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.open[entry.key] = entry
}

func (w *watches) remove(
	key string,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.open, key)
}

func (w *watches) inSpace(
	space string,
) (
	found []watch,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, entry := range slices.Collect(maps.Values(w.open)) {
		if entry.space == space {
			found = append(found, entry)
		}
	}
	return found
}
