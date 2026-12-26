package catalog

import (
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
)

type entryCollection struct {
	mu       sync.RWMutex
	revision uint64
	entries  []set.Entry
	order    func(a, b string) int
}

func New(
	order func(a, b string) int,
) Collection {
	return &entryCollection{order: order}
}

func (c *entryCollection) Enable(entry set.Entry) error {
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

func (c *entryCollection) Disable(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	before := len(c.entries)
	c.entries = slices.DeleteFunc(c.entries, func(held set.Entry) bool { return held.ID == id })
	if len(c.entries) != before {
		c.revision++
	}
}

func (c *entryCollection) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entries := slices.Clone(c.entries)
	slices.SortStableFunc(entries, c.byOrder)
	return Snapshot{Revision: c.revision, Entries: entries}
}

func (c *entryCollection) byOrder(
	a set.Entry,
	b set.Entry,
) int {
	return c.order(a.ID, b.ID)
}
