package storageport_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"

	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
)

func setThenBreakDisk(
	storage witstorage.Host,
	memory *memoryStorage,
	trapped error,
	disk error,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		if _, err := storage.Set(ctx, "kept", []byte("changed"), nil); err != nil {
			return err
		}
		memory.failure = disk
		return trapped
	}
}

func setRepeatedly(
	storage witstorage.Host,
	values []string,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		if err := setEach(ctx, storage, values); err != nil {
			return err
		}
		return errors.New("trapped")
	}
}

func setEach(
	ctx context.Context,
	storage witstorage.Host,
	values []string,
) error {
	for _, value := range values {
		if _, err := storage.Set(ctx, "kept", []byte(value), nil); err != nil {
			return err
		}
	}
	return nil
}

func newTransaction() migratorport.ExportMigrateStorage {
	return migrationhost.NewTransaction(migrationhost.NewStore(newMemoryRecords()))
}

func TestStorageJournalReportsAFailedUndo(t *testing.T) {
	trapped := errors.New("migrate trapped")
	disk := errors.New("disk")
	memory := seededStorage()

	err := newTransaction().Transact(context.Background(), owner, setThenBreakDisk(newStorage(memory), memory, trapped, disk))

	require.ErrorIs(t, err, trapped)
	require.ErrorIs(t, err, disk)
}

func TestStorageJournalRestoresTheFirstValueNotTheLatest(t *testing.T) {
	memory := seededStorage()

	err := newTransaction().Transact(context.Background(), owner, setRepeatedly(newStorage(memory), []string{"one", "two", "three"}))

	require.Error(t, err)
	require.Equal(t, []byte("original"), memory.entries["kept"].Value)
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
