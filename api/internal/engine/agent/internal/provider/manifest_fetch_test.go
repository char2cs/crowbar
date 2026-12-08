package provider_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

func newFetchStore() *memoryStore[domain.AgentModelManifestFetch] {
	return newMemoryStore(func(p domain.AgentModelManifestFetch) string { return p.ID })
}

func TestManifestFetchEnabled_DefaultsToOn(t *testing.T) {
	got, err := provider.NewManifestFetch(newFetchStore()).Enabled(t.Context())

	require.NoError(t, err)
	require.True(t, got)
}

func TestManifestFetch_DisableThenEnable(t *testing.T) {
	fetch := provider.NewManifestFetch(newFetchStore())

	require.NoError(t, fetch.Disable(t.Context()))
	off, offErr := fetch.Enabled(t.Context())
	require.NoError(t, fetch.Enable(t.Context()))
	on, onErr := fetch.Enabled(t.Context())

	require.NoError(t, offErr)
	require.NoError(t, onErr)
	require.False(t, off)
	require.True(t, on)
}

func TestManifestFetch_StoreFailuresAreWrapped(t *testing.T) {
	boom := errors.New("boom")
	store := newFetchStore()
	store.failing = boom
	fetch := provider.NewManifestFetch(store)

	_, getErr := fetch.Enabled(t.Context())

	require.ErrorIs(t, getErr, boom)
	require.ErrorIs(t, fetch.Enable(t.Context()), boom)
	require.ErrorIs(t, fetch.Disable(t.Context()), boom)
}
