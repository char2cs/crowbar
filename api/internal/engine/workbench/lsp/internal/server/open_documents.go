package server

import (
	"maps"
	"slices"
	"sync"
)

type openDocuments struct {
	mu   sync.Mutex
	uris map[string]struct{}
}

func newOpenDocuments() *openDocuments {
	return &openDocuments{uris: make(map[string]struct{})}
}

func (d *openDocuments) Add(
	uri string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.uris[uri] = struct{}{}
}

func (d *openDocuments) Remove(
	uri string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.uris, uri)
}

func (d *openDocuments) List() (
	uris []string,
) {
	d.mu.Lock()
	defer d.mu.Unlock()

	uris = slices.Sorted(maps.Keys(d.uris))
	return uris
}
