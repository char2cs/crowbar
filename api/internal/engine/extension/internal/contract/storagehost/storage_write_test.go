package storagehost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestStorageSet(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		value      string
		ifRevision *uint64
		baseline   uint64
		want       wittypes.Error
		revision   uint64
	}{
		{name: "stores and returns the revision", key: "a", value: "v", revision: 1},
		{name: "matching revision overwrites", key: "seed", value: "v", ifRevision: ptr(uint64(7)), revision: 1},
		{name: "stale revision conflicts with the current one", key: "seed", value: "v", ifRevision: ptr(uint64(1)), want: wittypes.ErrorConflict{Value: 7}},
		{name: "empty key is invalid", value: "v", want: wittypes.ErrorInvalid{Value: "storage key is empty"}},
		{name: "over the quota is full", key: "a", value: "12345", baseline: uint64(quota.MaxStorageBytes) - 7, want: wittypes.ErrorFull{}},
		{name: "exactly the quota is allowed", key: "a", value: "1234", baseline: uint64(quota.MaxStorageBytes) - 7, revision: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := newMemoryStorage()
			memory.entries["seed"] = storageop.Entry{Value: []byte("old"), Revision: 7}
			memory.baseline = tt.baseline

			result, err := newStorage(memory).Set(context.Background(), tt.key, []byte(tt.value), tt.ifRevision)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Equal(t, tt.revision, result.Ok)
		})
	}
}

func TestStorageSetCountsOnlyTheGrowthOfAnOverwrite(t *testing.T) {
	memory := newMemoryStorage()
	memory.entries["a"] = storageop.Entry{Value: []byte("12345678"), Revision: 1}
	memory.baseline = uint64(quota.MaxStorageBytes) - 8

	result, err := newStorage(memory).Set(context.Background(), "a", []byte("abcdefgh"), nil)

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
		{name: "stale revision conflicts and keeps the key", key: "a", ifRevision: ptr(uint64(9)), failed: true, remains: true},
		{name: "empty key is invalid", failed: true, remains: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := newMemoryStorage()
			memory.entries["a"] = storageop.Entry{Value: []byte("v"), Revision: 1}

			result, err := newStorage(memory).Delete(context.Background(), tt.key, tt.ifRevision)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			_, present := memory.entries["a"]
			require.Equal(t, tt.remains, present)
		})
	}
}

func TestStorageSetCountsHeldWrites(t *testing.T) {
	memory := newMemoryStorage()
	memory.baseline = uint64(quota.MaxStorageBytes) - 10
	storage := newStorage(memory)
	ctx := storageport.WithHeld(context.Background(), storageport.NewHeld(owner, memory.ports()))

	first, err := storage.Set(ctx, "a", []byte("12345678"), nil)
	require.NoError(t, err)
	full, err := storage.Set(ctx, "b", []byte("12345678"), nil)
	require.NoError(t, err)
	_, err = storage.Delete(ctx, "a", nil)
	require.NoError(t, err)
	freed, err := storage.Set(ctx, "b", []byte("12345678"), nil)
	require.NoError(t, err)

	require.False(t, first.Failed)
	require.True(t, full.Failed)
	require.False(t, freed.Failed)
	require.Empty(t, memory.entries)
}
