package storagehost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestStorageBlobPut(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		data     string
		baseline uint64
		want     wittypes.Error
		stored   []byte
	}{
		{name: "stores the blob", key: "icon", data: "png", stored: []byte("png")},
		{name: "empty key is invalid", data: "png", want: wittypes.ErrorInvalid{Value: "storage key is empty"}},
		{name: "kv and blobs share one quota", key: "icon", data: "png", baseline: uint64(quota.MaxStorageBytes) - 2, want: wittypes.ErrorFull{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := newMemoryStorage()
			memory.baseline = tt.baseline

			result, err := newStorage(memory).BlobPut(context.Background(), tt.key, []byte(tt.data))

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Equal(t, tt.stored, memory.blobs[tt.key])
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
		{name: "present blob", key: "icon", want: ptr([]uint8("png"))},
		{name: "missing blob is none", key: "other"},
		{name: "empty key is invalid", failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := newMemoryStorage()
			memory.blobs["icon"] = []byte("png")

			result, err := newStorage(memory).BlobGet(context.Background(), tt.key)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}

func TestStorageBlobDeleteAndList(t *testing.T) {
	memory := newMemoryStorage()
	memory.blobs["a/1"] = []byte("x")
	memory.blobs["b/1"] = []byte("y")
	storage := newStorage(memory)

	listed, err := storage.BlobList(context.Background(), "a/")
	require.NoError(t, err)
	require.Equal(t, []string{"a/1"}, listed.Ok)

	deleted, err := storage.BlobDelete(context.Background(), "a/1")
	require.NoError(t, err)
	require.False(t, deleted.Failed)
	require.NotContains(t, memory.blobs, "a/1")

	rejected, err := storage.BlobDelete(context.Background(), "")
	require.NoError(t, err)
	require.True(t, rejected.Failed)
}
