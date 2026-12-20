package loader

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenGivesIndependentHosts(t *testing.T) {
	tests := []struct {
		name  string
		hosts int
	}{
		{name: "two hosts", hosts: 2},
		{name: "four hosts", hosts: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkIndependentHosts(t, tt.hosts) })
	}
}

func checkIndependentHosts(
	t *testing.T,
	count int,
) {
	t.Helper()
	ctx := context.Background()
	loader := newTestLoader(ctx, t)
	opened := make([]Hosts, count)
	for index := range opened {
		hosts, err := loader.Open(ctx)
		require.NoError(t, err)
		require.NotEmpty(t, hosts.Options())
		opened[index] = hosts
	}
	for index, hosts := range opened {
		require.NoError(t, hosts.Close(ctx))
		requireRemainingOpen(t, opened[index+1:])
	}
}

func requireRemainingOpen(
	t *testing.T,
	remaining []Hosts,
) {
	t.Helper()
	for _, hosts := range remaining {
		require.NotEmpty(t, hosts.Options())
	}
}

func TestOpenSerialisesConcurrentBuilds(t *testing.T) {
	ctx := context.Background()
	loader := newTestLoader(ctx, t)
	const callers = 4
	opened := make([]Hosts, callers)
	errs := make([]error, callers)
	var group sync.WaitGroup
	for index := range opened {
		group.Add(1)
		go func() {
			defer group.Done()
			opened[index], errs[index] = loader.Open(ctx)
		}()
	}
	group.Wait()
	for index, hosts := range opened {
		require.NoError(t, errs[index])
		require.NoError(t, hosts.Close(ctx))
	}
}

func TestOpenWithCancelledContext(t *testing.T) {
	ctx := context.Background()
	loader := newTestLoader(ctx, t)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	hosts, err := loader.Open(cancelled)
	requireCancelledOrOpen(ctx, t, hosts, err)

	again, err := loader.Open(ctx)
	require.NoError(t, err)
	require.NoError(t, again.Close(ctx))
}

func requireCancelledOrOpen(
	ctx context.Context,
	t *testing.T,
	hosts Hosts,
	err error,
) {
	t.Helper()
	if err != nil {
		require.Nil(t, hosts)
		require.ErrorIs(t, err, context.Canceled)
		return
	}
	require.NoError(t, hosts.Close(ctx))
}
