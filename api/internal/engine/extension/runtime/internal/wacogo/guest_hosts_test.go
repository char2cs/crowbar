package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenHostsGivesIndependentHosts(t *testing.T) {
	ctx := context.Background()
	loader := newTestLoader(ctx, t)
	first, err := loader.openHosts(ctx)
	require.NoError(t, err)
	second, err := loader.openHosts(ctx)
	require.NoError(t, err)
	require.NotSame(t, first.stub, second.stub)
	require.NotSame(t, first.linked, second.linked)
	require.NotEmpty(t, first.Options())
	require.NotEmpty(t, second.Options())
	require.NoError(t, first.Close(ctx))
	require.NotEmpty(t, second.Options())
	require.NoError(t, second.Close(ctx))
}

func TestOpenHostsHonoursCancelledContextWhileWaiting(t *testing.T) {
	ctx := context.Background()
	loader := newTestLoader(ctx, t)
	loader.building <- struct{}{}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	hosts, err := loader.openHosts(cancelled)
	require.Nil(t, hosts)
	require.ErrorIs(t, err, context.Canceled)
	<-loader.building
	hosts, err = loader.openHosts(ctx)
	require.NoError(t, err)
	require.NoError(t, hosts.Close(ctx))
}
