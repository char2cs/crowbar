package pathlock

import (
	"strings"
	"sync"
)

type Table struct {
	mu      sync.Mutex
	entries map[string]*entry
}

func New() *Table {
	return &Table{entries: map[string]*entry{}}
}

func (t *Table) Lock(
	path string,
) (
	unlock func(),
) {
	key := strings.ToLower(path)
	held := t.join(key)
	held.mu.Lock()
	return func() {
		held.mu.Unlock()
		t.leave(key, held)
	}
}

func (t *Table) join(
	path string,
) *entry {
	t.mu.Lock()
	defer t.mu.Unlock()
	held, ok := t.entries[path]
	if !ok {
		held = &entry{}
		t.entries[path] = held
	}
	held.users++
	return held
}

func (t *Table) leave(
	path string,
	held *entry,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	held.users--
	if held.users == 0 {
		delete(t.entries, path)
	}
}
