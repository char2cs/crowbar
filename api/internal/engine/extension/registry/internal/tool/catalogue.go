package tool

import (
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const reservedCoreServers = 1

type Catalogue interface {
	Set(
		extensionID string,
		definitions []Definition,
	)
	Drop(extensionID string)
	Tools(extensionID string) []Definition
	Hermes(installOrder []string) (selection Selection)
}

type catalogue struct {
	mu    sync.RWMutex
	lists map[string][]Definition
}

func NewCatalogue() Catalogue {
	return &catalogue{lists: make(map[string][]Definition)}
}

func (c *catalogue) Set(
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

func (c *catalogue) Drop(extensionID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.lists, extensionID)
}

func (c *catalogue) Tools(extensionID string) []Definition {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return slices.Clone(c.lists[extensionID])
}

func (c *catalogue) Hermes(installOrder []string) (selection Selection) {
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
