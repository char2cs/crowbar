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
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			loader := newTestLoader(ctx, t)
			opened := make([]Hosts, tt.hosts)
			for index := range opened {
				hosts, err := loader.Open(ctx)
				require.NoError(t, err)
				require.NotEmpty(t, hosts.Options())
				opened[index] = hosts
			}
			for index, hosts := range opened {
				require.NoError(t, hosts.Close(ctx))
				for _, remaining := range opened[index+1:] {
					require.NotEmpty(t, remaining.Options())
				}
			}
		})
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
	if err != nil {
		require.Nil(t, hosts)
		require.ErrorIs(t, err, context.Canceled)
	} else {
		require.NoError(t, hosts.Close(ctx))
	}

	again, err := loader.Open(ctx)
	require.NoError(t, err)
	require.NoError(t, again.Close(ctx))
}
