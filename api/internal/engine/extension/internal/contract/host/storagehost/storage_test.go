package storagehost_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/callhost/calltest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/constrainthost/constrainttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/decorationhost/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/eventhost/eventtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost/logtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/migrationhost/migrationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/settinghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/settinghost/settingtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestImportsFillTheRuntimeHost(t *testing.T) {
	memory := storagetest.NewMemoryStorage()
	table := calltest.NewTable()
	rig := constrainttest.NewConstraintRig()
	decorations := decorationtest.NewDecorationRig()

	host := runtime.Host{
		Storage:     storagetest.NewStorage(memory),
		Settings:    settinghost.New(storagetest.Owner, settingtest.NewSettings(nil, nil)),
		Events:      eventtest.NewEvents(&eventtest.RecordedFacts{}, &eventtest.SteppingClock{Current: scopetest.Epoch()}),
		Calls:       calltest.NewCalls(storagetest.Owner, table),
		Log:         logtest.NewLog(&bytes.Buffer{}, &eventtest.SteppingClock{Current: scopetest.Epoch()}, &logtest.RecordedStatus{}),
		Migration:   migrationhost.New(storagetest.Owner, migrationhost.NewStore(migrationtest.NewMemoryRecords())),
		Constraints: rig.Imports,
		Decorations: decorations.Imports,
	}

	require.NotNil(t, host.Storage)
}

func TestStorageGet(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		wantErr bool
		want    *runtime.StorageEntry
	}{
		{name: "present key returns value and revision", key: "a", want: &runtime.StorageEntry{Value: []byte("one"), Revision: 1}},
		{name: "missing key returns none", key: "b"},
		{name: "empty key is invalid", key: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := storagetest.NewMemoryStorage()
			memory.Entries["a"] = model.Entry{Value: []byte("one"), Revision: 1}

			result, err := storagetest.NewStorage(memory).Get(context.Background(), tt.key)

			require.NoError(t, err)
			require.Equal(t, tt.wantErr, result.Failed)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}

func memoryWithKeys(
	keys ...string,
) (
	memory *storagetest.MemoryStorage,
) {
	memory = storagetest.NewMemoryStorage()
	for _, key := range keys {
		memory.Entries[key] = model.Entry{Value: []byte("v")}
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
			memory.Failure = tt.failure

			result, err := storagetest.NewStorage(memory).List(context.Background(), tt.prefix)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}

func TestStorageBatch(t *testing.T) {
	tests := []struct {
		name     string
		ops      []runtime.StorageOp
		baseline uint64
		failed   bool
		keys     []string
	}{
		{name: "sets and deletes apply together", ops: []runtime.StorageOp{storagetest.SetOp("b", "2"), storagetest.DeleteOp("a")}, keys: []string{"b"}},
		{name: "an unknown op is invalid and applies nothing", ops: []runtime.StorageOp{storagetest.SetOp("b", "2"), nil}, failed: true, keys: []string{"a"}},
		{name: "an empty key is invalid", ops: []runtime.StorageOp{storagetest.SetOp("", "2")}, failed: true, keys: []string{"a"}},
		{name: "growth past the quota is full", ops: []runtime.StorageOp{storagetest.SetOp("b", "123")}, baseline: uint64(ceiling.MaxStorageBytes) - 3, failed: true, keys: []string{"a"}},
		{name: "a delete frees room for a set in the same batch", ops: []runtime.StorageOp{storagetest.DeleteOp("a"), storagetest.SetOp("b", "12")}, baseline: uint64(ceiling.MaxStorageBytes) - 2, keys: []string{"b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := storagetest.NewMemoryStorage()
			memory.Entries["a"] = model.Entry{Value: []byte("1"), Revision: 1}
			memory.Baseline = tt.baseline

			result, err := storagetest.NewStorage(memory).Batch(context.Background(), tt.ops)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			keys, listErr := memory.List(context.Background(), storagetest.Owner, "")
			require.NoError(t, listErr)
			require.Equal(t, tt.keys, keys)
		})
	}
}

func TestStorageBlobPut(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		data     string
		baseline uint64
		want     runtime.Error
		stored   []byte
	}{
		{name: "stores the blob", key: "icon", data: "png", stored: []byte("png")},
		{name: "empty key is invalid", data: "png", want: runtime.ErrorInvalid{Value: "storage key is empty"}},
		{name: "kv and blobs share one quota", key: "icon", data: "png", baseline: uint64(ceiling.MaxStorageBytes) - 2, want: runtime.ErrorFull{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := storagetest.NewMemoryStorage()
			memory.Baseline = tt.baseline

			result, err := storagetest.NewStorage(memory).BlobPut(context.Background(), tt.key, []byte(tt.data))

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Equal(t, tt.stored, memory.Blobs[tt.key])
		})
	}
}

func TestStorageBlobGet(t *testing.T) {
	tests := []struct {
		name   string
		key    string
		want   *[]uint8
		failed bool
	}{
		{name: "present blob", key: "icon", want: foldertest.Ptr([]uint8("png"))},
		{name: "missing blob is none", key: "other"},
		{name: "empty key is invalid", failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := storagetest.NewMemoryStorage()
			memory.Blobs["icon"] = []byte("png")

			result, err := storagetest.NewStorage(memory).BlobGet(context.Background(), tt.key)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}

func TestStorageBlobDeleteAndList(t *testing.T) {
	memory := storagetest.NewMemoryStorage()
	memory.Blobs["a/1"] = []byte("x")
	memory.Blobs["b/1"] = []byte("y")
	storage := storagetest.NewStorage(memory)

	listed, err := storage.BlobList(context.Background(), "a/")
	require.NoError(t, err)
	require.Equal(t, []string{"a/1"}, listed.Ok)

	deleted, err := storage.BlobDelete(context.Background(), "a/1")
	require.NoError(t, err)
	require.False(t, deleted.Failed)
	require.NotContains(t, memory.Blobs, "a/1")

	rejected, err := storage.BlobDelete(context.Background(), "")
	require.NoError(t, err)
	require.True(t, rejected.Failed)
}

func failedSet(
	ctx context.Context,
	storage storagehost.Storage,
) bool {
	result, _ := storage.Set(ctx, "k", []byte("v"), nil)
	return result.Failed
}

func failedDelete(
	ctx context.Context,
	storage storagehost.Storage,
) bool {
	result, _ := storage.Delete(ctx, "k", nil)
	return result.Failed
}

func failedBlobPut(
	ctx context.Context,
	storage storagehost.Storage,
) bool {
	result, _ := storage.BlobPut(ctx, "k", []byte("v"))
	return result.Failed
}

func failedBlobDelete(
	ctx context.Context,
	storage storagehost.Storage,
) bool {
	result, _ := storage.BlobDelete(ctx, "k")
	return result.Failed
}

func TestStorageRememberReadsBeforeAnyWrite(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context, storage storagehost.Storage) bool
	}{
		{name: "set", call: failedSet},
		{name: "delete", call: failedDelete},
		{name: "blob put", call: failedBlobPut},
		{name: "blob delete", call: failedBlobDelete},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := storagetest.NewMemoryStorage()
			memory.Failure = errors.New("disk")

			failed := tt.call(context.Background(), storagetest.NewStorage(memory))

			require.True(t, failed)
			require.Empty(t, memory.Entries)
			require.Empty(t, memory.Blobs)
		})
	}
}

func TestStorageSet(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		value      string
		ifRevision *uint64
		baseline   uint64
		want       runtime.Error
		revision   uint64
	}{
		{name: "stores and returns the revision", key: "a", value: "v", revision: 1},
		{name: "matching revision overwrites", key: "seed", value: "v", ifRevision: foldertest.Ptr(uint64(7)), revision: 1},
		{name: "stale revision conflicts with the current one", key: "seed", value: "v", ifRevision: foldertest.Ptr(uint64(1)), want: runtime.ErrorConflict{Value: 7}},
		{name: "empty key is invalid", value: "v", want: runtime.ErrorInvalid{Value: "storage key is empty"}},
		{name: "over the quota is full", key: "a", value: "12345", baseline: uint64(ceiling.MaxStorageBytes) - 7, want: runtime.ErrorFull{}},
		{name: "exactly the quota is allowed", key: "a", value: "1234", baseline: uint64(ceiling.MaxStorageBytes) - 7, revision: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := storagetest.NewMemoryStorage()
			memory.Entries["seed"] = model.Entry{Value: []byte("old"), Revision: 7}
			memory.Baseline = tt.baseline

			result, err := storagetest.NewStorage(memory).Set(context.Background(), tt.key, []byte(tt.value), tt.ifRevision)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Equal(t, tt.revision, result.Ok)
		})
	}
}

func TestStorageSetCountsOnlyTheGrowthOfAnOverwrite(t *testing.T) {
	memory := storagetest.NewMemoryStorage()
	memory.Entries["a"] = model.Entry{Value: []byte("12345678"), Revision: 1}
	memory.Baseline = uint64(ceiling.MaxStorageBytes) - 8

	result, err := storagetest.NewStorage(memory).Set(context.Background(), "a", []byte("abcdefgh"), nil)

	require.NoError(t, err)
	require.False(t, result.Failed)
}

func TestStorageDelete(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		ifRevision *uint64
		failed     bool
		remains    bool
	}{
		{name: "removes the key", key: "a"},
		{name: "stale revision conflicts and keeps the key", key: "a", ifRevision: foldertest.Ptr(uint64(9)), failed: true, remains: true},
		{name: "empty key is invalid", failed: true, remains: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := storagetest.NewMemoryStorage()
			memory.Entries["a"] = model.Entry{Value: []byte("v"), Revision: 1}

			result, err := storagetest.NewStorage(memory).Delete(context.Background(), tt.key, tt.ifRevision)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			_, present := memory.Entries["a"]
			require.Equal(t, tt.remains, present)
		})
	}
}
