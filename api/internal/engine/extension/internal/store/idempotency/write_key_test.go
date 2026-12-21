package idempotency_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
)

func TestWriteKeysAreDistinctPerCallImportAndOrdinal(t *testing.T) {
	stored := idempotency.WriteKey{Call: "k", Import: "threads.create", Ordinal: 0}
	tests := []struct {
		name  string
		probe idempotency.WriteKey
		found bool
	}{
		{name: "same key", probe: stored, found: true},
		{name: "other call", probe: idempotency.WriteKey{Call: "other", Import: "threads.create", Ordinal: 0}},
		{name: "other import", probe: idempotency.WriteKey{Call: "k", Import: "operations.start", Ordinal: 0}},
		{name: "other ordinal", probe: idempotency.WriteKey{Call: "k", Import: "threads.create", Ordinal: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			store := idempotency.New(newMemoryRecords(), newFakeClock())
			require.NoError(t, store.Ledger.Remember(ctx, stored, []byte("a"), []byte("r")))

			_, found, err := store.Ledger.Replay(ctx, tt.probe, []byte("a"))

			require.NoError(t, err)
			require.Equal(t, tt.found, found)
		})
	}
}
