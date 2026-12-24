package pathlock

import "sync"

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
	held := t.join(path)
	held.mu.Lock()
	return func() {
		held.mu.Unlock()
		t.leave(path, held)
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
