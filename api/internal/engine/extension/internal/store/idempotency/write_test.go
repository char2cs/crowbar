package idempotency_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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

func TestReplayWithoutEarlierWrite(t *testing.T) {
	store := idempotency.New(newMemoryRecords(), newFakeClock())

	got, found, err := store.Replay(context.Background(), replayKey(), []byte("a"))

	require.NoError(t, err)
	require.False(t, found)
	require.Nil(t, got)
}

func TestReplayWithSameArgumentsReturnsFirstResult(t *testing.T) {
	got, found, err := rememberedStore(t).Replay(context.Background(), replayKey(), []byte("a"))

	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, []byte("first"), got)
}

func TestReplayWithDifferentArgumentsDiverges(t *testing.T) {
	_, found, err := rememberedStore(t).Replay(context.Background(), replayKey(), []byte("b"))

	require.ErrorIs(t, err, model.ErrInvalid)
	require.ErrorContains(t, err, "replay diverged")
	require.False(t, found)
}
