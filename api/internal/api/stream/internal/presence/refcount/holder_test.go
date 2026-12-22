package refcount_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"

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

type gatedResource struct {
	err     error
	entered chan context.Context
	gate    chan struct{}
	stopped chan string
}

func newGatedResource() *gatedResource {
	return &gatedResource{
		entered: make(chan context.Context, 8),
		gate:    make(chan struct{}),
		stopped: make(chan string, 8),
	}
}

func (g *gatedResource) Start(
	ctx context.Context,
	_ string,
) error {
	g.entered <- ctx
	<-g.gate
	return g.err
}

func (g *gatedResource) Stop(
	_ context.Context,
	key string,
) {
	g.stopped <- key
}

func gated() (
	rc *refcount.Holder,
	res *gatedResource,
) {
	res = newGatedResource()
	return refcount.New(map[subscription.Kind][]refcount.Resource{subscription.Chat: {res}}), res
}

func holding(
	ctx context.Context,
	rc *refcount.Holder,
) (
	result chan error,
) {
	result = make(chan error, 1)
	go func() { result <- rc.Hold(ctx, threadScope("a")) }()
	return result
}

func TestRefcount_AHolderThatLeavesDuringTheStartDoesNotEndItForTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rc, res := gated()
		ctx, leave := context.WithCancel(t.Context())
		first := holding(ctx, rc)
		startCtx := <-res.entered
		second := holding(t.Context(), rc)
		synctest.Wait()

		leave()
		require.ErrorIs(t, <-first, context.Canceled)
		require.NoError(t, startCtx.Err())
		close(res.gate)

		require.NoError(t, <-second)
		require.Empty(t, res.stopped)
		rc.Release(t.Context(), threadScope("a"))
		require.Equal(t, "a", <-res.stopped)
		require.Empty(t, res.entered)
	})
}

func TestRefcount_AResourceNobodyWaitsForIsStoppedOnceStarted(t *testing.T) {
	rc, res := gated()
	ctx, leave := context.WithCancel(t.Context())
	first := holding(ctx, rc)
	<-res.entered

	leave()
	require.ErrorIs(t, <-first, context.Canceled)
	require.Empty(t, res.stopped)
	close(res.gate)

	require.Equal(t, "a", <-res.stopped)
}

func TestRefcount_AHolderThatComesBackDuringTheStartJoinsIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rc, res := gated()
		ctx, leave := context.WithCancel(t.Context())
		first := holding(ctx, rc)
		<-res.entered
		leave()
		require.ErrorIs(t, <-first, context.Canceled)

		again := holding(t.Context(), rc)
		synctest.Wait()
		close(res.gate)

		require.NoError(t, <-again)
		require.Empty(t, res.stopped)
		rc.Release(t.Context(), threadScope("a"))
		require.Equal(t, "a", <-res.stopped)
		require.Empty(t, res.entered)
	})
}

func TestRefcount_AFailedStartReachesEveryHolderAndIsTriedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rc, res := gated()
		res.err = errors.New("refused")
		first := holding(t.Context(), rc)
		<-res.entered
		second := holding(t.Context(), rc)
		synctest.Wait()
		close(res.gate)
		require.ErrorIs(t, <-first, res.err)
		require.ErrorIs(t, <-second, res.err)
		require.Empty(t, res.entered)

		third := holding(t.Context(), rc)

		require.ErrorIs(t, <-third, res.err)
		<-res.entered
		require.Empty(t, res.stopped)
	})
}
