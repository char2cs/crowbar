package storagehost_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/eventhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/valuehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
)

const owner extension.ID = "git"

type memoryStorage struct {
	entries  map[string]storageop.Entry
	blobs    map[string][]byte
	revision uint64
	baseline uint64
	failure  error
}

func newMemoryStorage() *memoryStorage {
	return &memoryStorage{entries: map[string]storageop.Entry{}, blobs: map[string][]byte{}}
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

func newStorage(
	memory *memoryStorage,
) *storagehost.Storage {
	return storagehost.NewStorage(owner, memory.ports())
}

func TestImportsFillTheRuntimeHost(t *testing.T) {
	memory := newMemoryStorage()
	table := newTable()
	rig := newConstraintRig()
	decorations := newDecorationRig()

	host := wit.Imports{
		Storage:     newStorage(memory),
		Settings:    valuehost.NewSettings(owner, &fakeSettings{}),
		Events:      newEvents(&recordedFacts{}, &steppingClock{now: epoch()}),
		Calls:       newCalls(owner, table),
		Log:         newLog(&bytes.Buffer{}, &steppingClock{now: epoch()}, &recordedStatus{}),
		Migration:   migrationhost.NewMigration(owner, migrationhost.NewMigrationStore(newMemoryRecords())),
		Constraints: rig.imports,
		Decorations: decorations.imports,
	}

	require.NotNil(t, host.Storage)
}

func callContext() context.Context {
	return bound.Bind(context.Background(), model.Context{SpaceID: "space-1", SpaceRoot: "/work", TraceID: "trace-1"})
}

func TestStorageGet(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		wantErr bool
		want    *witstorage.Entry
	}{
		{name: "present key returns value and revision", key: "a", want: &witstorage.Entry{Value: []byte("one"), Revision: 1}},
		{name: "missing key returns none", key: "b"},
		{name: "empty key is invalid", key: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := newMemoryStorage()
			memory.entries["a"] = storageop.Entry{Value: []byte("one"), Revision: 1}

			result, err := newStorage(memory).Get(context.Background(), tt.key)

			require.NoError(t, err)
			require.Equal(t, tt.wantErr, result.Failed)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}

func memoryWithKeys(
	keys ...string,
) (
	memory *memoryStorage,
) {
	memory = newMemoryStorage()
	for _, key := range keys {
		memory.entries[key] = storageop.Entry{Value: []byte("v")}
	}
	return memory
}

func TestStorageList(t *testing.T) {
	tests := []struct {
		name    string
		prefix  string
		failure error
		want    []string
		failed  bool
	}{
		{name: "prefix selects keys", prefix: "a/", want: []string{"a/1", "a/2"}},
		{name: "store failure surfaces as failed", failure: errors.New("disk"), failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := memoryWithKeys("a/1", "a/2", "b/1")
			memory.failure = tt.failure

			result, err := newStorage(memory).List(context.Background(), tt.prefix)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}

type steppingClock struct{ now time.Time }

func (c *steppingClock) Now() time.Time { return c.now }

func newEvents(
	emitted *recordedFacts,
	clock scope.ContextClock,
) *eventhost.Events {
	return eventhost.NewEvents(owner, fakeSchemas{"git.review-changed": reviewSchema}, emitted, hostAtomic{}, clock)
}

func newCalls(
	extension extension.ID,
	table continuation.Table,
) *callhost.Calls {
	return callhost.NewCalls(extension, table.Waiter, table.Settler)
}

func newLog(
	out *bytes.Buffer,
	clock scope.ContextClock,
	status loghost.LogStatus,
) *loghost.Log {
	logger := slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return loghost.NewLog(owner, logger, clock, status)
}

type recordedStatus struct {
	lines   map[extension.ID][]loghost.LogStatusLine
	failure error
}

func (r *recordedStatus) Replace(
	_ context.Context,
	extension extension.ID,
	lines []loghost.LogStatusLine,
) error {
	r.lines[extension] = lines
	return r.failure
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
