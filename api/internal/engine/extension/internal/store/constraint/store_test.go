package constraint_test

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

type memoryRecords struct {
	mu    sync.Mutex
	items map[string]constraint.Record
}

func newMemoryRecords() *memoryRecords {
	return &memoryRecords{items: map[string]constraint.Record{}}
}

func (m *memoryRecords) FindByKey(
	_ context.Context,
	id string,
) (
	*constraint.Record,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	return &item, nil
}

func (m *memoryRecords) Save(
	_ context.Context,
	item constraint.Record,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.Extension] = item
	return nil
}

func (m *memoryRecords) Delete(
	_ context.Context,
	id string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}

func (m *memoryRecords) has(
	id string,
) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.items[id]
	return ok
}

func lockDeny() constraint.Rule {
	return constraint.Rule{On: constraint.FileWrite, Effect: constraint.Deny, Reason: "Read-only: this branch is locked"}
}

func reparent() constraint.Rule {
	return constraint.Rule{On: constraint.Move, Effect: constraint.Run, Then: "git.reparent"}
}
