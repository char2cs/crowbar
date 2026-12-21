package migrationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
)

type memoryRecords struct {
	records map[string]migrationhost.MigrationRecord
	failure error
}

func newMemoryRecords() *memoryRecords {
	return &memoryRecords{records: map[string]migrationhost.MigrationRecord{}}
}

func (m *memoryRecords) FindByKey(
	_ context.Context,
	id string,
) (
	*migrationhost.MigrationRecord,
	error,
) {
	record, found := m.records[id]
	if !found {
		return nil, m.failure
	}
	return &record, m.failure
}

func (m *memoryRecords) Save(
	_ context.Context,
	item migrationhost.MigrationRecord,
) error {
	m.records[item.Extension] = item
	return m.failure
}

func (m *memoryRecords) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.records, id)
	return m.failure
}

func putAll(
	store *migrationhost.MigrationStore,
	puts map[string]string,
) error {
	for key, value := range puts {
		if err := store.Put(context.Background(), owner, key, []byte(value)); err != nil {
			return err
		}
	}
	return nil
}

func TestMigrationStore(t *testing.T) {
	tests := []struct {
		name      string
		puts      map[string]string
		discarded extension.ID
		want      map[string][]byte
	}{
		{name: "nothing kept reads empty", want: map[string][]byte{}},
		{name: "puts accumulate per key", puts: map[string]string{"a": "1", "b": "2"}, want: map[string][]byte{"a": []byte("1"), "b": []byte("2")}},
		{name: "discard drops every record", puts: map[string]string{"a": "1"}, discarded: owner, want: map[string][]byte{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := migrationhost.NewMigrationStore(newMemoryRecords())
			require.NoError(t, putAll(store, tt.puts))
			require.NoError(t, store.Discard(context.Background(), tt.discarded))

			got, err := store.Read(context.Background(), owner)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestMigrationStoreKeepsOwnersApart(t *testing.T) {
	store := migrationhost.NewMigrationStore(newMemoryRecords())
	require.NoError(t, store.Put(context.Background(), owner, "a", []byte("1")))

	got, err := store.Read(context.Background(), "other")

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestMigrationStoreSurfacesStoreFailures(t *testing.T) {
	boom := errors.New("disk")
	records := newMemoryRecords()
	records.failure = boom
	store := migrationhost.NewMigrationStore(records)

	require.ErrorIs(t, store.Put(context.Background(), owner, "a", nil), boom)
	_, readErr := store.Read(context.Background(), owner)
	require.ErrorIs(t, readErr, boom)
	require.ErrorIs(t, store.Discard(context.Background(), owner), boom)
}
