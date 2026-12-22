package space

import (
	"maps"
	"slices"
	"sync"
)

type openSpaces struct {
	mu  sync.Mutex
	ids map[string]struct{}
}

func NewSet() Set {
	return &openSpaces{ids: map[string]struct{}{}}
}

func (o *openSpaces) Add(
	id string,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ids[id] = struct{}{}
}

func (o *openSpaces) Remove(
	id string,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.ids, id)
}

func (o *openSpaces) List() (
	ids []string,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Sorted(maps.Keys(o.ids))
}
