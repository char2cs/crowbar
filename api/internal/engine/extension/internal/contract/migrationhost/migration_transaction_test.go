package migrationhost_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
)

func writeAll(
	storage witstorage.Host,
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

type commits struct {
	memory  *memoryStorage
	failure error
	calls   int
}

func (c *commits) Check(
	_ string,
	_ []byte,
) error {
	return nil
}

func (c *commits) Commit(
	_ context.Context,
	_ extension.ID,
	changes changeset.Changes,
	transaction func(write func(native any) error) error,
) error {
	c.calls++
	if c.failure != nil {
		return c.failure
	}
	return transaction(func(any) error {
		c.apply(changes)
		return nil
	})
}

func (c *commits) apply(
	changes changeset.Changes,
) {
	for _, next := range changes.Entries {
		c.memory.entries[next.Key] = storageop.Entry{Value: next.Value, Revision: next.Revision}
		if next.Deleted {
			delete(c.memory.entries, next.Key)
		}
	}
	for _, next := range changes.Blobs {
		c.memory.blobs[next.Key] = next.Data
		if next.Deleted {
			delete(c.memory.blobs, next.Key)
		}
	}
}

type versions struct {
	stored []int
}

func (v *versions) Migrate(
	_ context.Context,
	_ extension.ID,
	version int,
	write func(native any) error,
) error {
	if err := write(nil); err != nil {
		return err
	}
	v.stored = append(v.stored, version)
	return nil
}

func newTransaction(
	memory *memoryStorage,
) migratorport.ExportMigrateStorage {
	ports := memory.ports()
	ports.Commits = &commits{memory: memory}
	return migrationhost.NewTransaction(ports, &versions{})
}

func transaction(
	memory *memoryStorage,
	committer *commits,
	stored *versions,
) migratorport.ExportMigrateStorage {
	ports := memory.ports()
	ports.Commits = committer
	return migrationhost.NewTransaction(ports, stored)
}

func TestMigrationTransactionCommits(t *testing.T) {
	memory := seededStorage()
	stored := &versions{}
	subject := transaction(memory, &commits{memory: memory}, stored)

	err := subject.Transact(context.Background(), owner, 2, writeAll(newStorage(memory)))

	require.NoError(t, err)
	require.Equal(t, []byte("new"), memory.entries["fresh"].Value)
	require.NotContains(t, memory.entries, "kept")
	require.NotContains(t, memory.blobs, "old")
	require.Equal(t, []int{2}, stored.stored)
}

func TestMigrationTransactionRollsBackStorageAndKeepsHandoff(t *testing.T) {
	boom := errors.New("migrate trapped")
	memory := seededStorage()
	committer := &commits{memory: memory}
	stored := &versions{}
	write := writeAll(newStorage(memory))

	err := transaction(memory, committer, stored).Transact(context.Background(), owner, 2, func(ctx context.Context) error {
		if writeErr := write(ctx); writeErr != nil {
			return writeErr
		}
		return boom
	})

	require.ErrorIs(t, err, boom)
	require.Zero(t, committer.calls)
	require.Empty(t, stored.stored)
	require.Equal(t, seededStorage().entries, memory.entries)
	require.Equal(t, seededStorage().blobs, memory.blobs)
}

func TestMigrationTransactionRollsBackWhenTheHandoffCannotBeDropped(t *testing.T) {
	boom := errors.New("disk")
	memory := seededStorage()
	stored := &versions{}
	subject := transaction(memory, &commits{memory: memory, failure: boom}, stored)

	err := subject.Transact(context.Background(), owner, 2, writeAll(newStorage(memory)))

	require.ErrorIs(t, err, boom)
	require.Empty(t, stored.stored)
	require.Equal(t, seededStorage().entries, memory.entries)
}

func TestMigrationTransactionJournalsOnlyItsOwnExtension(t *testing.T) {
	memory := seededStorage()
	boom := errors.New("trapped")
	write := writeAll(newStorage(memory))

	err := newTransaction(memory).Transact(context.Background(), "other", 2, func(ctx context.Context) error {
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
