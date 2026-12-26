package tool

import (
	"slices"
	"sync"
)

type serverCatalogue struct {
	mu    sync.RWMutex
	lists map[string][]Definition
}

func NewCatalogue() Catalogue {
	return &serverCatalogue{lists: make(map[string][]Definition)}
}

func (c *serverCatalogue) Set(
	extensionID string,
	definitions []Definition,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(definitions) == 0 {
		delete(c.lists, extensionID)
		return
	}
	c.lists[extensionID] = slices.Clone(definitions)
}

func (c *serverCatalogue) Drop(extensionID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.lists, extensionID)
}

func (c *serverCatalogue) Tools(extensionID string) []Definition {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return slices.Clone(c.lists[extensionID])
}
