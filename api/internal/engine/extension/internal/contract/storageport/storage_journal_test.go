package storageport_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

func setThenBreakDisk(
	storage *contract.Storage,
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
	storage *contract.Storage,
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
	storage *contract.Storage,
	values []string,
) error {
	for _, value := range values {
		if _, err := storage.Set(ctx, "kept", []byte(value), nil); err != nil {
			return err
		}
	}
	return nil
}

func newTransaction() *contract.MigrationTransaction {
	return contract.NewMigrationTransaction(contract.NewMigrationStore(newMemoryRecords()))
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
