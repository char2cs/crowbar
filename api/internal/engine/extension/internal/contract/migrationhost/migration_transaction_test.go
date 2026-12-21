package migrationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storagehost"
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
