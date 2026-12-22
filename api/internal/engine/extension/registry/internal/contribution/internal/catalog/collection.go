package catalog

import (
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
)

type Collection interface {
	Enable(entry set.Entry) error
	Disable(id string)
	Snapshot() Snapshot
}

type collection struct {
	mu       sync.RWMutex
	revision uint64
	entries  []set.Entry
}

func New() Collection {
	return &collection{}
}

func (c *collection) Enable(entry set.Entry) error {
	if err := check.Fields(check.Field{Key: "id", Value: entry.ID}); err != nil {
		return err
	}
	if err := set.Check(entry.Contributions); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.revision++
	position := slices.IndexFunc(c.entries, func(held set.Entry) bool { return held.ID == entry.ID })
	if position < 0 {
		c.entries = append(c.entries, entry)
		return nil
	}
	c.entries[position] = entry
	return nil
}

func (c *collection) Disable(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	before := len(c.entries)
	c.entries = slices.DeleteFunc(c.entries, func(held set.Entry) bool { return held.ID == id })
	if len(c.entries) != before {
		c.revision++
	}
}

func (c *collection) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return Snapshot{Revision: c.revision, Entries: slices.Clone(c.entries)}
}
