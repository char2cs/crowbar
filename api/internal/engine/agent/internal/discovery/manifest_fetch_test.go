package discovery_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
)

func TestManifestFetch_DefaultsToEnabledAndPersistsTheSwitch(t *testing.T) {
	ctx := context.Background()
	fetch := discovery.NewManifestFetch(newMemoryStore())

	enabled, err := fetch.Enabled(ctx)
	require.NoError(t, err)
	assert.True(t, enabled)
	assert.Equal(t, discovery.ManifestFetchOn, fetch.Policy(ctx))

	require.NoError(t, fetch.Disable(ctx))
	enabled, err = fetch.Enabled(ctx)
	require.NoError(t, err)
	assert.False(t, enabled)
	assert.Equal(t, discovery.ManifestFetchOff, fetch.Policy(ctx))
}

func TestManifestFetch_StoreFailuresAreReported(t *testing.T) {
	ctx := context.Background()
	store := newMemoryStore()
	store.err = errors.New("disk gone")
	fetch := discovery.NewManifestFetch(store)

	_, err := fetch.Enabled(ctx)
	require.ErrorIs(t, err, store.err)
	require.ErrorIs(t, fetch.Enable(ctx), store.err)
	assert.Equal(t, discovery.ManifestFetchOn, fetch.Policy(ctx), "an unreadable switch leaves fetching on, as develop")
}
