package pathlock

import "strings"

func (t *Table) Size() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.entries)
}

func (t *Table) Users(
	path string,
) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	held, ok := t.entries[strings.ToLower(path)]
	if !ok {
		return 0
	}
	return held.users
}
