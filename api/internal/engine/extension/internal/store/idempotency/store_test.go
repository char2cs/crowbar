package idempotency_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
)

type memoryRecords struct {
	mu    sync.Mutex
	items map[string]idempotency.Record
}

func newMemoryRecords() *memoryRecords {
	return &memoryRecords{items: map[string]idempotency.Record{}}
}

func (m *memoryRecords) FindByKey(
	_ context.Context,
	id string,
) (
	*idempotency.Record,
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
	item idempotency.Record,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.Key] = item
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

func (m *memoryRecords) size() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.items)
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Unix(1_700_000_000, 0)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(
	d time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestNewStoresThroughTheGivenRecords(t *testing.T) {
	records := newMemoryRecords()
	store := idempotency.New(records, newFakeClock())

	require.NoError(t, store.Remember(context.Background(), idempotency.WriteKey{Call: "k"}, nil, []byte("r")))
	require.Equal(t, 1, records.size())
}
