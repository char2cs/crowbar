package loader

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenHostsGivesIndependentHosts(t *testing.T) {
	ctx := context.Background()
	core := newTestLoader(ctx, t).(*linker)
	opened, err := core.Open(ctx)
	require.NoError(t, err)
	first := opened.(*linkedHosts)
	require.NoError(t, err)
	another, err := core.Open(ctx)
	require.NoError(t, err)
	second := another.(*linkedHosts)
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
	core := newTestLoader(ctx, t).(*linker)
	core.building <- struct{}{}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	hosts, err := core.Open(cancelled)
	require.Nil(t, hosts)
	require.ErrorIs(t, err, context.Canceled)
	<-core.building
	hosts, err = core.Open(ctx)
	require.NoError(t, err)
	require.NoError(t, hosts.Close(ctx))
}
