package manifestfetch_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/manifestfetch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManifestFetch_DefaultsToEnabledAndPersistsTheSwitch(t *testing.T) {
	ctx := context.Background()
	fetch := manifestfetch.NewFetch(newMemoryStore())

	enabled, err := fetch.Enabled(ctx)
	require.NoError(t, err)
	assert.True(t, enabled)
	assert.Equal(t, modelprobe.ManifestFetchOn, fetch.Policy(ctx))

	require.NoError(t, fetch.Disable(ctx))
	enabled, err = fetch.Enabled(ctx)
	require.NoError(t, err)
	assert.False(t, enabled)
	assert.Equal(t, modelprobe.ManifestFetchOff, fetch.Policy(ctx))
}

func TestManifestFetch_StoreFailuresAreReported(t *testing.T) {
	ctx := context.Background()
	store := newMemoryStore()
	store.err = errors.New("disk gone")
	fetch := manifestfetch.NewFetch(store)

	_, err := fetch.Enabled(ctx)
	require.ErrorIs(t, err, store.err)
	require.ErrorIs(t, fetch.Enable(ctx), store.err)
	assert.Equal(t, modelprobe.ManifestFetchOn, fetch.Policy(ctx), "an unreadable switch leaves fetching on, as develop")
}

func newMemoryStore() *memoryStore {
	return &memoryStore{rows: map[string]selection.ManifestSetting{}}
}

type memoryStore struct {
	mu   sync.Mutex
	rows map[string]selection.ManifestSetting
	err  error
}

func (s *memoryStore) FindByKey(
	_ context.Context,
	id string,
) (
	*selection.ManifestSetting,
	error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return nil, s.err
	}
	row, ok := s.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (s *memoryStore) Save(
	_ context.Context,
	item selection.ManifestSetting,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	s.rows[item.ID] = item
	return nil
}

func (s *memoryStore) Delete(
	_ context.Context,
	id string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.rows, id)
	return nil
}
