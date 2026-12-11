package extension

import (
	"maps"
	"slices"
	"sync"
)

type openSpaces struct {
	mu  sync.Mutex
	ids map[string]struct{}
}

func newOpenSpaces() *openSpaces {
	return &openSpaces{ids: map[string]struct{}{}}
}

func (o *openSpaces) add(
	id string,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ids[id] = struct{}{}
}

func (o *openSpaces) remove(
	id string,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.ids, id)
}

func (o *openSpaces) list() (
	ids []string,
) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Sorted(maps.Keys(o.ids))
}
