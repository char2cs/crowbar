package tool

import (
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const reservedCoreServers = 1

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

func (c *serverCatalogue) Hermes(installOrder []string) (selection Selection) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	slots := ceiling.MaxHermesServers - reservedCoreServers
	for _, extensionID := range installOrder {
		if len(c.lists[extensionID]) == 0 {
			continue
		}
		if len(selection.Included) < slots {
			selection.Included = append(selection.Included, extensionID)
			continue
		}
		selection.Left = append(selection.Left, extensionID)
	}
	return selection
}
