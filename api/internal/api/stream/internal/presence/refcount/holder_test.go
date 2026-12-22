package refcount_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
)

type fakeResource struct {
	mu      sync.Mutex
	err     error
	started []string
	stopped []string
	live    map[string]int
	overlap bool
}

func (f *fakeResource) Start(
	_ context.Context,
	key string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	if f.live == nil {
		f.live = map[string]int{}
	}
	f.live[key]++
	f.overlap = f.overlap || f.live[key] > 1
	f.started = append(f.started, key)
	return nil
}

func (f *fakeResource) Stop(
	_ context.Context,
	key string,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.live[key]--
	f.stopped = append(f.stopped, key)
}

func threadScope(key string) subscription.Scope {
	return subscription.Scope{Kind: subscription.Chat, Key: key}
}

func TestRefcount_StartsOnceAndStopsWithTheLastHolder(t *testing.T) {
	res := &fakeResource{}
	rc := refcount.New(map[subscription.Kind][]refcount.Resource{subscription.Chat: {res}})

	require.NoError(t, rc.Hold(t.Context(), threadScope("a")))
	require.NoError(t, rc.Hold(t.Context(), threadScope("a")))
	require.NoError(t, rc.Hold(t.Context(), threadScope("b")))
	rc.Release(t.Context(), threadScope("a"))
	assert.Empty(t, res.stopped)
	rc.Release(t.Context(), threadScope("a"))
	rc.Release(t.Context(), threadScope("b"))

	assert.Equal(t, []string{"a", "b"}, res.started)
	assert.Equal(t, []string{"a", "b"}, res.stopped)
}

func TestRefcount_UnmanagedKindsAndUnheldReleasesAreNoops(t *testing.T) {
	res := &fakeResource{}
	rc := refcount.New(map[subscription.Kind][]refcount.Resource{subscription.Chat: {res}})

	require.NoError(t, rc.Hold(t.Context(), subscription.Scope{Kind: subscription.Lsp, Key: "x"}))
	rc.Release(t.Context(), subscription.Scope{Kind: subscription.Lsp, Key: "x"})
	rc.Release(t.Context(), threadScope("never"))

	assert.Empty(t, res.started)
	assert.Empty(t, res.stopped)
}

func TestRefcount_FailedStartReleasesEarlierResourcesAndIsRetryable(t *testing.T) {
	boom := errors.New("boom")
	first := &fakeResource{}
	second := &fakeResource{err: boom}
	rc := refcount.New(map[subscription.Kind][]refcount.Resource{subscription.Files: {first, second}})
	scope := subscription.Scope{Kind: subscription.Files, Key: "w"}

	require.ErrorIs(t, rc.Hold(t.Context(), scope), boom)
	assert.Equal(t, []string{"w"}, first.stopped)

	second.err = nil
	require.NoError(t, rc.Hold(t.Context(), scope))
	assert.Equal(t, []string{"w"}, second.started)
	assert.Equal(t, []string{"w", "w"}, first.started)
}

func TestRefcount_ConcurrentHoldsNeverOverlapAStartWithItsStop(t *testing.T) {
	tests := []struct {
		name    string
		workers int
	}{
		{"two clients", 2},
		{"many clients", 32},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := &fakeResource{}
			rc := refcount.New(map[subscription.Kind][]refcount.Resource{subscription.Chat: {res}})
			require.NoError(t, churn(t.Context(), rc, tt.workers))

			assert.False(t, res.overlap)
			assert.Len(t, res.stopped, len(res.started))
		})
	}
}

func churn(
	ctx context.Context,
	rc *refcount.Holder,
	workers int,
) (
	err error,
) {
	var group errgroup.Group
	for range workers {
		group.Go(func() error { return holdAndRelease(ctx, rc, 20) })
	}
	return group.Wait()
}

func holdAndRelease(
	ctx context.Context,
	rc *refcount.Holder,
	rounds int,
) (
	err error,
) {
	for range rounds {
		if err := rc.Hold(ctx, threadScope("a")); err != nil {
			return err
		}
		rc.Release(ctx, threadScope("a"))
	}
	return nil
}
