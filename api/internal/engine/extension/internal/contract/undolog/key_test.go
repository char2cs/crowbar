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

func failAfterSetting(
	storage *storagehost.Storage,
	writeOn func(inside context.Context) context.Context,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		if _, err := storage.Set(writeOn(ctx), "fresh", []byte("v"), nil); err != nil {
			return err
		}
		return errors.New("trapped")
	}
}

func insideContext(
	inside context.Context,
) context.Context {
	return inside
}

func unrelatedContext(
	_ context.Context,
) context.Context {
	return context.Background()
}

func TestStorageJournalOnlyFollowsTheTransactionContext(t *testing.T) {
	tests := []struct {
		name     string
		writeOn  func(inside context.Context) context.Context
		survives bool
	}{
		{name: "a write on the transaction context is undone", writeOn: insideContext},
		{name: "a write on an unrelated context stays", writeOn: unrelatedContext, survives: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := migrationtest.SeededStorage()
			transaction := migrationhost.NewTransaction(migrationhost.NewStore(migrationtest.NewMemoryRecords()))

			err := transaction.Transact(context.Background(), storagetest.Owner, failAfterSetting(storagetest.NewStorage(memory), tt.writeOn))

			require.Error(t, err)
			require.Equal(t, tt.survives, memory.Entries["fresh"].Value != nil)
		})
	}
}
