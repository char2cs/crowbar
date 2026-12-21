package storageport_test

import (
	"context"
	"errors"
	"testing"

	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
)

func failAfterSetting(
	storage witstorage.Host,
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
			memory := seededStorage()
			transaction := migrationhost.NewTransaction(migrationhost.NewStore(newMemoryRecords()))

			err := transaction.Transact(context.Background(), owner, failAfterSetting(newStorage(memory), tt.writeOn))

			require.Error(t, err)
			require.Equal(t, tt.survives, memory.entries["fresh"].Value != nil)
		})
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

func newMemoryRecords() *memoryRecords {
	return &memoryRecords{records: map[string]migrationhost.MigrationRecord{}}
}

type memoryRecords struct {
	records map[string]migrationhost.MigrationRecord
	failure error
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

const owner extension.ID = "git"

func newStorage(
	memory *memoryStorage,
) witstorage.Host {
	return storagehost.New(owner, memory.ports())
}

func newMemoryStorage() *memoryStorage {
	return &memoryStorage{entries: map[string]storageop.Entry{}, blobs: map[string][]byte{}}
}
