package storagehost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storagehost"
)

func failedSet(
	ctx context.Context,
	storage *storagehost.Storage,
) bool {
	result, _ := storage.Set(ctx, "k", []byte("v"), nil)
	return result.Failed
}

func failedDelete(
	ctx context.Context,
	storage *storagehost.Storage,
) bool {
	result, _ := storage.Delete(ctx, "k", nil)
	return result.Failed
}

func failedBlobPut(
	ctx context.Context,
	storage *storagehost.Storage,
) bool {
	result, _ := storage.BlobPut(ctx, "k", []byte("v"))
	return result.Failed
}

func failedBlobDelete(
	ctx context.Context,
	storage *storagehost.Storage,
) bool {
	result, _ := storage.BlobDelete(ctx, "k")
	return result.Failed
}

func TestStorageRememberReadsBeforeAnyWrite(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context, storage *storagehost.Storage) bool
	}{
		{name: "set", call: failedSet},
		{name: "delete", call: failedDelete},
		{name: "blob put", call: failedBlobPut},
		{name: "blob delete", call: failedBlobDelete},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := newMemoryStorage()
			memory.failure = errors.New("disk")

			failed := tt.call(context.Background(), newStorage(memory))

			require.True(t, failed)
			require.Empty(t, memory.entries)
			require.Empty(t, memory.blobs)
		})
	}
}
