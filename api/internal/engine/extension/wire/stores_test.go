package wire_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/engine/extension/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

type migrations struct {
	mu    sync.Mutex
	items map[string]record.Migration
}

func (m *migrations) FindByKey(
	_ context.Context,
	id string,
) (
	*record.Migration,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, found := m.items[id]
	if !found {
		return nil, nil
	}
	return &item, nil
}

func (m *migrations) Save(
	_ context.Context,
	item record.Migration,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.Extension] = item
	return nil
}

func (m *migrations) Delete(
	_ context.Context,
	id string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}

func TestStoresHandoff_PutKeepsEntriesPerOwner(t *testing.T) {
	held := &migrations{items: map[string]record.Migration{}}
	stores := wire.Stores{Migration: held}

	require.NoError(t, stores.Handoff("git").Put(t.Context(), "locks/", []byte("a")))
	require.NoError(t, stores.Handoff("other").Put(t.Context(), "locks/", []byte("b")))

	for owner, want := range map[string]string{"git": "a", "other": "b"} {
		stored, err := held.FindByKey(t.Context(), owner)
		require.NoError(t, err)
		var kept map[string][]byte
		require.NoError(t, json.Unmarshal(stored.Entries, &kept))
		require.Equal(t, map[string][]byte{"locks/": []byte(want)}, kept)
	}
}

func TestStoresMigrate(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)

	require.NoError(t, wire.Stores{}.Migrate(db))
	require.NoError(t, wire.Stores{}.Migrate(db))

	require.True(t, db.Migrator().HasTable(&record.Revision{}))
	require.True(t, db.Migrator().HasTable("extension_decorations"))
}
