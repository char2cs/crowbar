package migrationhost_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
)

func writeAll(
	storage *storagehost.Storage,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		if _, err := storage.Set(ctx, "kept", []byte("changed"), nil); err != nil {
			return err
		}
		if _, err := storage.Set(ctx, "kept", []byte("changed twice"), nil); err != nil {
			return err
		}
		if _, err := storage.Set(ctx, "fresh", []byte("new"), nil); err != nil {
			return err
		}
		if _, err := storage.Delete(ctx, "gone", nil); err != nil {
			return err
		}
		if _, err := storage.Batch(ctx, []witstorage.Op{setOp("batched", "b"), deleteOp("kept")}); err != nil {
			return err
		}
		if _, err := storage.BlobPut(ctx, "icon", []byte("new icon")); err != nil {
			return err
		}
		_, err := storage.BlobDelete(ctx, "old")
		return err
	}
}

func seededStorage() *memoryStorage {
	memory := newMemoryStorage()
	memory.entries["kept"] = storageop.Entry{Value: []byte("original"), Revision: 1}
	memory.entries["gone"] = storageop.Entry{Value: []byte("bye"), Revision: 2}
	memory.blobs["icon"] = []byte("old icon")
	memory.blobs["old"] = []byte("legacy")
	return memory
}

func TestMigrationTransactionCommits(t *testing.T) {
	memory := seededStorage()
	store := migrationhost.NewMigrationStore(newMemoryRecords())
	require.NoError(t, store.Put(context.Background(), owner, "lock", []byte("1")))

	err := migrationhost.NewMigrationTransaction(store).Transact(context.Background(), owner, writeAll(newStorage(memory)))

	require.NoError(t, err)
	require.Equal(t, []byte("new"), memory.entries["fresh"].Value)
	require.NotContains(t, memory.entries, "kept")
	require.NotContains(t, memory.blobs, "old")
	kept, readErr := store.Read(context.Background(), owner)
	require.NoError(t, readErr)
	require.Empty(t, kept)
}

func TestMigrationTransactionRollsBackStorageAndKeepsHandoff(t *testing.T) {
	boom := errors.New("migrate trapped")
	memory := seededStorage()
	store := migrationhost.NewMigrationStore(newMemoryRecords())
	require.NoError(t, store.Put(context.Background(), owner, "lock", []byte("1")))
	write := writeAll(newStorage(memory))

	err := migrationhost.NewMigrationTransaction(store).Transact(context.Background(), owner, func(ctx context.Context) error {
		if writeErr := write(ctx); writeErr != nil {
			return writeErr
		}
		return boom
	})

	require.ErrorIs(t, err, boom)
	require.Equal(t, []byte("original"), memory.entries["kept"].Value)
	require.Equal(t, []byte("bye"), memory.entries["gone"].Value)
	require.NotContains(t, memory.entries, "fresh")
	require.NotContains(t, memory.entries, "batched")
	require.Equal(t, []byte("old icon"), memory.blobs["icon"])
	require.Equal(t, []byte("legacy"), memory.blobs["old"])
	kept, readErr := store.Read(context.Background(), owner)
	require.NoError(t, readErr)
	require.Len(t, kept, 1)
}

func TestMigrationTransactionRollsBackWhenTheHandoffCannotBeDropped(t *testing.T) {
	memory := seededStorage()
	records := newMemoryRecords()
	store := migrationhost.NewMigrationStore(records)
	records.failure = errors.New("disk")

	err := migrationhost.NewMigrationTransaction(store).Transact(context.Background(), owner, writeAll(newStorage(memory)))

	require.Error(t, err)
	require.Equal(t, []byte("original"), memory.entries["kept"].Value)
	require.NotContains(t, memory.entries, "fresh")
}

func TestMigrationTransactionJournalsOnlyItsOwnExtension(t *testing.T) {
	memory := seededStorage()
	store := migrationhost.NewMigrationStore(newMemoryRecords())
	boom := errors.New("trapped")
	write := writeAll(newStorage(memory))

	err := migrationhost.NewMigrationTransaction(store).Transact(context.Background(), "other", func(ctx context.Context) error {
		if writeErr := write(ctx); writeErr != nil {
			return writeErr
		}
		return boom
	})

	require.ErrorIs(t, err, boom)
	require.Equal(t, []byte("new"), memory.entries["fresh"].Value)
}

type memoryStorage struct {
	entries  map[string]storageop.Entry
	blobs    map[string][]byte
	revision uint64
	baseline uint64
	failure  error
}

func (m *memoryStorage) Get(
	_ context.Context,
	_ extension.ID,
	key string,
) (
	entry storageop.Entry,
	found bool,
	err error,
) {
	entry, found = m.entries[key]
	return entry, found, m.failure
}

func (m *memoryStorage) List(
	_ context.Context,
	_ extension.ID,
	prefix string,
) (
	keys []string,
	err error,
) {
	for key := range m.entries {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys, m.failure
}

func (m *memoryStorage) Set(
	_ context.Context,
	_ extension.ID,
	key string,
	value []byte,
	ifRevision *uint64,
) (
	revision uint64,
	err error,
) {
	current := m.entries[key]
	if ifRevision != nil && *ifRevision != current.Revision {
		return 0, storageop.Conflict{Revision: current.Revision}
	}
	m.revision++
	m.entries[key] = storageop.Entry{Value: value, Revision: m.revision}
	return m.revision, m.failure
}

func (m *memoryStorage) Delete(
	_ context.Context,
	_ extension.ID,
	key string,
	ifRevision *uint64,
) error {
	current := m.entries[key]
	if ifRevision != nil && *ifRevision != current.Revision {
		return storageop.Conflict{Revision: current.Revision}
	}
	delete(m.entries, key)
	return m.failure
}

func (m *memoryStorage) Batch(
	ctx context.Context,
	owner extension.ID,
	ops []storageop.StorageOp,
) error {
	for _, op := range ops {
		if err := m.apply(ctx, owner, op); err != nil {
			return err
		}
	}
	return nil
}

func (m *memoryStorage) apply(
	ctx context.Context,
	owner extension.ID,
	op storageop.StorageOp,
) (
	err error,
) {
	if op.Kind == storageop.StorageSet {
		_, err = m.Set(ctx, owner, op.Key, op.Value, op.IfRevision)
		return err
	}
	return m.Delete(ctx, owner, op.Key, op.IfRevision)
}

func (m *memoryStorage) GetBlob(
	_ context.Context,
	_ extension.ID,
	key string,
) (
	data []byte,
	found bool,
	err error,
) {
	data, found = m.blobs[key]
	return data, found, m.failure
}

func (m *memoryStorage) ListBlobs(
	_ context.Context,
	_ extension.ID,
	prefix string,
) (
	keys []string,
	err error,
) {
	for key := range m.blobs {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys, m.failure
}

func (m *memoryStorage) PutBlob(
	_ context.Context,
	_ extension.ID,
	key string,
	data []byte,
) error {
	m.blobs[key] = data
	return m.failure
}

func (m *memoryStorage) DeleteBlob(
	_ context.Context,
	_ extension.ID,
	key string,
) error {
	delete(m.blobs, key)
	return m.failure
}

func (m *memoryStorage) Used(
	_ context.Context,
	_ extension.ID,
) (
	bytes uint64,
	err error,
) {
	bytes = m.baseline
	for _, entry := range m.entries {
		bytes += uint64(len(entry.Value))
	}
	for _, data := range m.blobs {
		bytes += uint64(len(data))
	}
	return bytes, nil
}

func (m *memoryStorage) ports() storageport.StoragePorts {
	return storageport.StoragePorts{Entries: m, Writes: m, Batches: m, Blobs: m, Puts: m, Usage: m}
}
