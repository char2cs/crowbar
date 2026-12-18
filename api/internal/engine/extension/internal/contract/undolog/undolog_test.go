package undolog_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost/migrationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
)

func setThenBreakDisk(
	storage *storagehost.Storage,
	memory *storagetest.MemoryStorage,
	trapped error,
	disk error,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		if _, err := storage.Set(ctx, "kept", []byte("changed"), nil); err != nil {
			return err
		}
		memory.Failure = disk
		return trapped
	}
}

func setRepeatedly(
	storage *storagehost.Storage,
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
	storage *storagehost.Storage,
	values []string,
) error {
	for _, value := range values {
		if _, err := storage.Set(ctx, "kept", []byte(value), nil); err != nil {
			return err
		}
	}
	return nil
}

func newTransaction() *migrationhost.Transaction {
	return migrationhost.NewTransaction(migrationhost.NewStore(migrationtest.NewMemoryRecords()))
}

func TestStorageJournalReportsAFailedUndo(t *testing.T) {
	trapped := errors.New("migrate trapped")
	disk := errors.New("disk")
	memory := migrationtest.SeededStorage()

	err := newTransaction().Transact(context.Background(), storagetest.Owner, setThenBreakDisk(storagetest.NewStorage(memory), memory, trapped, disk))

	require.ErrorIs(t, err, trapped)
	require.ErrorIs(t, err, disk)
}

func TestStorageJournalRestoresTheFirstValueNotTheLatest(t *testing.T) {
	memory := migrationtest.SeededStorage()

	err := newTransaction().Transact(context.Background(), storagetest.Owner, setRepeatedly(storagetest.NewStorage(memory), []string{"one", "two", "three"}))

	require.Error(t, err)
	require.Equal(t, []byte("original"), memory.Entries["kept"].Value)
}
