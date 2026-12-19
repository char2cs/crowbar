package migrationhost_test

import (
	"context"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type memoryRecords struct {
	Records map[string]migrationhost.Record
	Failure error
}

func (m *memoryRecords) FindByKey(
	_ context.Context,
	id string,
) (
	*migrationhost.Record,
	error,
) {
	record, found := m.Records[id]
	if !found {
		return nil, m.Failure
	}
	return &record, m.Failure
}

func (m *memoryRecords) Save(
	_ context.Context,
	item migrationhost.Record,
) error {
	m.Records[item.Extension] = item
	return m.Failure
}

func (m *memoryRecords) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.Records, id)
	return m.Failure
}

func NewMemoryRecords() *memoryRecords {
	return &memoryRecords{Records: map[string]migrationhost.Record{}}
}

func SeededStorage() *memoryStorage {
	memory := NewMemoryStorage()
	memory.Entries["kept"] = model.Entry{Value: []byte("original"), Revision: 1}
	memory.Entries["gone"] = model.Entry{Value: []byte("bye"), Revision: 2}
	memory.Blobs["icon"] = []byte("old icon")
	memory.Blobs["old"] = []byte("legacy")
	return memory
}

func DeleteOp(
	key string,
) runtime.StorageOp {
	return runtime.StorageOpDelete{Value: runtime.Tuple2[string, *uint64]{F0: key}}
}

type memoryStorage struct {
	Entries  map[string]model.Entry
	Blobs    map[string][]byte
	Revision uint64
	Baseline uint64
	Failure  error
}

func (m *memoryStorage) Get(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
) (
	entry model.Entry,
	found bool,
	err error,
) {
	entry, found = m.Entries[key]
	return entry, found, m.Failure
}

func (m *memoryStorage) List(
	_ context.Context,
	_ domain.ExtensionID,
	prefix string,
) (
	keys []string,
	err error,
) {
	for key := range m.Entries {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys, m.Failure
}

func (m *memoryStorage) Set(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
	value []byte,
	ifRevision *uint64,
) (
	revision uint64,
	err error,
) {
	current := m.Entries[key]
	if ifRevision != nil && *ifRevision != current.Revision {
		return 0, fault.Conflict{Revision: current.Revision}
	}
	m.Revision++
	m.Entries[key] = model.Entry{Value: value, Revision: m.Revision}
	return m.Revision, m.Failure
}

func (m *memoryStorage) Delete(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
	ifRevision *uint64,
) error {
	current := m.Entries[key]
	if ifRevision != nil && *ifRevision != current.Revision {
		return fault.Conflict{Revision: current.Revision}
	}
	delete(m.Entries, key)
	return m.Failure
}

func (m *memoryStorage) Batch(
	ctx context.Context,
	owner domain.ExtensionID,
	ops []storageop.StorageOp,
) error {
	for _, op := range ops {
		if err := m.Apply(ctx, owner, op); err != nil {
			return err
		}
	}
	return nil
}

func (m *memoryStorage) Apply(
	ctx context.Context,
	owner domain.ExtensionID,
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
	_ domain.ExtensionID,
	key string,
) (
	data []byte,
	found bool,
	err error,
) {
	data, found = m.Blobs[key]
	return data, found, m.Failure
}

func (m *memoryStorage) ListBlobs(
	_ context.Context,
	_ domain.ExtensionID,
	prefix string,
) (
	keys []string,
	err error,
) {
	for key := range m.Blobs {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys, m.Failure
}

func (m *memoryStorage) PutBlob(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
	data []byte,
) error {
	m.Blobs[key] = data
	return m.Failure
}

func (m *memoryStorage) DeleteBlob(
	_ context.Context,
	_ domain.ExtensionID,
	key string,
) error {
	delete(m.Blobs, key)
	return m.Failure
}

func (m *memoryStorage) Used(
	_ context.Context,
	_ domain.ExtensionID,
) (
	bytes uint64,
	err error,
) {
	bytes = m.Baseline
	for _, entry := range m.Entries {
		bytes += uint64(len(entry.Value))
	}
	for _, data := range m.Blobs {
		bytes += uint64(len(data))
	}
	return bytes, nil
}

func (m *memoryStorage) Ports() storagehost.Ports {
	return storagehost.Ports{Entries: m, Writes: m, Batches: m, Blobs: m, Puts: m, Usage: m}
}

func NewMemoryStorage() *memoryStorage {
	return &memoryStorage{Entries: map[string]model.Entry{}, Blobs: map[string][]byte{}}
}

func NewStorage(
	memory *memoryStorage,
) storagehost.Storage {
	return storagehost.New(Owner, memory.Ports())
}

const Owner domain.ExtensionID = "git"

func SetOp(
	key string,
	value string,
) runtime.StorageOp {
	return runtime.StorageOpSet{Value: runtime.Tuple3[string, []uint8, *uint64]{F0: key, F1: []byte(value)}}
}
