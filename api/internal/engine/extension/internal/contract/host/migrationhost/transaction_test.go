package migrationhost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func writeAll(
	storage storagehost.Storage,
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
		if _, err := storage.Batch(ctx, []runtime.StorageOp{SetOp("batched", "b"), DeleteOp("kept")}); err != nil {
			return err
		}
		if _, err := storage.BlobPut(ctx, "icon", []byte("new icon")); err != nil {
			return err
		}
		_, err := storage.BlobDelete(ctx, "old")
		return err
	}
}

func TestMigrationTransactionCommits(t *testing.T) {
	memory := SeededStorage()
	store := migrationhost.NewStore(NewMemoryRecords())
	require.NoError(t, store.Put(context.Background(), Owner, "lock", []byte("1")))

	err := migrationhost.NewTransaction(store).Transact(context.Background(), Owner, writeAll(NewStorage(memory)))

	require.NoError(t, err)
	require.Equal(t, []byte("new"), memory.Entries["fresh"].Value)
	require.NotContains(t, memory.Entries, "kept")
	require.NotContains(t, memory.Blobs, "old")
	kept, readErr := store.Read(context.Background(), Owner)
	require.NoError(t, readErr)
	require.Empty(t, kept)
}

func TestMigrationTransactionRollsBackStorageAndKeepsHandoff(t *testing.T) {
	boom := errors.New("migrate trapped")
	memory := SeededStorage()
	store := migrationhost.NewStore(NewMemoryRecords())
	require.NoError(t, store.Put(context.Background(), Owner, "lock", []byte("1")))
	write := writeAll(NewStorage(memory))

	err := migrationhost.NewTransaction(store).Transact(context.Background(), Owner, func(ctx context.Context) error {
		if writeErr := write(ctx); writeErr != nil {
			return writeErr
		}
		return boom
	})

	require.ErrorIs(t, err, boom)
	require.Equal(t, []byte("original"), memory.Entries["kept"].Value)
	require.Equal(t, []byte("bye"), memory.Entries["gone"].Value)
	require.NotContains(t, memory.Entries, "fresh")
	require.NotContains(t, memory.Entries, "batched")
	require.Equal(t, []byte("old icon"), memory.Blobs["icon"])
	require.Equal(t, []byte("legacy"), memory.Blobs["old"])
	kept, readErr := store.Read(context.Background(), Owner)
	require.NoError(t, readErr)
	require.Len(t, kept, 1)
}

func TestMigrationTransactionRollsBackWhenTheHandoffCannotBeDropped(t *testing.T) {
	memory := SeededStorage()
	records := NewMemoryRecords()
	store := migrationhost.NewStore(records)
	records.Failure = errors.New("disk")

	err := migrationhost.NewTransaction(store).Transact(context.Background(), Owner, writeAll(NewStorage(memory)))

	require.Error(t, err)
	require.Equal(t, []byte("original"), memory.Entries["kept"].Value)
	require.NotContains(t, memory.Entries, "fresh")
}

func TestMigrationTransactionJournalsOnlyItsOwnExtension(t *testing.T) {
	memory := SeededStorage()
	store := migrationhost.NewStore(NewMemoryRecords())
	boom := errors.New("trapped")
	write := writeAll(NewStorage(memory))

	err := migrationhost.NewTransaction(store).Transact(context.Background(), "other", func(ctx context.Context) error {
		if writeErr := write(ctx); writeErr != nil {
			return writeErr
		}
		return boom
	})

	require.ErrorIs(t, err, boom)
	require.Equal(t, []byte("new"), memory.Entries["fresh"].Value)
}
