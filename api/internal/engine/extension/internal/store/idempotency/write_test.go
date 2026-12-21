package idempotency_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
)

func replayKey() idempotency.WriteKey {
	return idempotency.WriteKey{Call: "k", Import: "threads.create", Ordinal: 2}
}

func rememberedStore(
	t *testing.T,
) *idempotency.Store {
	t.Helper()
	store := idempotency.New(newMemoryRecords(), newFakeClock())
	require.NoError(t, store.Remember(context.Background(), replayKey(), []byte("a"), []byte("first")))
	return store
}

func emptyStore(
	t *testing.T,
) *idempotency.Store {
	t.Helper()
	return idempotency.New(newMemoryRecords(), newFakeClock())
}

func TestReplay(t *testing.T) {
	tests := []struct {
		name      string
		store     func(*testing.T) *idempotency.Store
		args      []byte
		wantFound bool
		wantGot   []byte
		wantErr   error
	}{
		{name: "without earlier write", store: emptyStore, args: []byte("a")},
		{name: "same arguments return first result", store: rememberedStore, args: []byte("a"), wantFound: true, wantGot: []byte("first")},
		{name: "different arguments diverge", store: rememberedStore, args: []byte("b"), wantErr: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found, err := tt.store(t).Replay(context.Background(), replayKey(), tt.args)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantFound, found)
			require.Equal(t, tt.wantGot, got)
		})
	}
}
