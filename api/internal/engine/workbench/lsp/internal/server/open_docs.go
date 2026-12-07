package server

import (
	"maps"
	"slices"
	"sync"
)

type OpenDocs struct {
	mu   sync.Mutex
	uris map[string]struct{}
}

func NewOpenDocs() *OpenDocs {
	return &OpenDocs{uris: make(map[string]struct{})}
}

func (d *OpenDocs) Add(
	uri string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.uris[uri] = struct{}{}
}

func (d *OpenDocs) Remove(
	uri string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.uris, uri)
}

func (d *OpenDocs) List() (
	uris []string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()

	uris = slices.Sorted(maps.Keys(d.uris))
	return uris
}
