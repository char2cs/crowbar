package contract_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func setOp(
	key string,
	value string,
) runtime.StorageOp {
	return runtime.StorageOpSet{Value: runtime.Tuple3[string, []uint8, *uint64]{F0: key, F1: []byte(value)}}
}

func deleteOp(
	key string,
) runtime.StorageOp {
	return runtime.StorageOpDelete{Value: runtime.Tuple2[string, *uint64]{F0: key}}
}

func TestStorageBatch(t *testing.T) {
	tests := []struct {
		name     string
		ops      []runtime.StorageOp
		baseline uint64
		failed   bool
		keys     []string
	}{
		{name: "sets and deletes apply together", ops: []runtime.StorageOp{setOp("b", "2"), deleteOp("a")}, keys: []string{"b"}},
		{name: "an unknown op is invalid and applies nothing", ops: []runtime.StorageOp{setOp("b", "2"), nil}, failed: true, keys: []string{"a"}},
		{name: "an empty key is invalid", ops: []runtime.StorageOp{setOp("", "2")}, failed: true, keys: []string{"a"}},
		{name: "growth past the quota is full", ops: []runtime.StorageOp{setOp("b", "123")}, baseline: uint64(model.MaxStorageBytes) - 3, failed: true, keys: []string{"a"}},
		{name: "a delete frees room for a set in the same batch", ops: []runtime.StorageOp{deleteOp("a"), setOp("b", "12")}, baseline: uint64(model.MaxStorageBytes) - 2, keys: []string{"b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memory := newMemoryStorage()
			memory.entries["a"] = model.Entry{Value: []byte("1"), Revision: 1}
			memory.baseline = tt.baseline

			result, err := newStorage(memory).Batch(context.Background(), tt.ops)

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
			keys, listErr := memory.List(context.Background(), owner, "")
			require.NoError(t, listErr)
			require.Equal(t, tt.keys, keys)
		})
	}
}
