package opendoc

import (
	"maps"
	"slices"
	"sync"
)

type Set struct {
	mu   sync.Mutex
	uris map[string]struct{}
}

func New() *Set {
	return &Set{uris: make(map[string]struct{})}
}

func (d *Set) Add(
	uri string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.uris[uri] = struct{}{}
}

func (d *Set) Remove(
	uri string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.uris, uri)
}

func (d *Set) List() (
	uris []string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()

	uris = slices.Sorted(maps.Keys(d.uris))
	return uris
}
