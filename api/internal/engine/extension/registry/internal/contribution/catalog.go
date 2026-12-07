package contribution

import (
	"slices"
	"sync"
)

type Catalog struct {
	mu       sync.RWMutex
	revision uint64
	entries  []Entry
}

func NewCatalog() *Catalog {
	return &Catalog{}
}

func (c *Catalog) Enable(entry Entry) error {
	if err := requireFields(field{key: "id", value: entry.ID}); err != nil {
		return err
	}
	if err := Check(entry.Contributions); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.revision++
	position := slices.IndexFunc(c.entries, func(held Entry) bool { return held.ID == entry.ID })
	if position < 0 {
		c.entries = append(c.entries, entry)
		return nil
	}
	c.entries[position] = entry
	return nil
}

func (c *Catalog) Disable(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	before := len(c.entries)
	c.entries = slices.DeleteFunc(c.entries, func(held Entry) bool { return held.ID == id })
	if len(c.entries) != before {
		c.revision++
	}
}

func (c *Catalog) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return Snapshot{Revision: c.revision, Entries: slices.Clone(c.entries)}
}
