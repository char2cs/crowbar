package mcp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestStream_ListChanged(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r := newRig()
	require.NoError(t, r.access.Start(ctx))
	notices, err := r.access.Stream(ctx, gitRequest(nil))
	require.NoError(t, err)
	other := gitRequest(nil)
	other.Server = "crw_other"
	otherNotices, err := r.access.Stream(ctx, other)
	require.NoError(t, err)

	require.NoError(t, r.bus.handler(ctx, event.Fact{Name: event.ExtensionActivated, Target: "git"}))
	require.NoError(t, r.bus.handler(ctx, event.Fact{Name: event.ExtensionChanged, Target: "git"}))
	require.NoError(t, r.bus.handler(ctx, event.Fact{Name: event.ExtensionChanged, Target: "git"}))

	require.JSONEq(t, `{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}`, string(<-notices))
	require.Empty(t, otherNotices)
	cancel()
	_, open := <-notices
	require.False(t, open)
}

func TestStream_VerifyFailure(t *testing.T) {
	r := newRig()
	r.runners.err = agent.ErrUnauthorized

	_, err := r.access.Stream(context.Background(), gitRequest(nil))

	require.ErrorIs(t, err, agent.ErrUnauthorized)
}

func TestStart_SubscribeFailure(t *testing.T) {
	r := newRig()
	r.bus.err = problem.ErrUnavailable

	require.ErrorIs(t, r.access.Start(context.Background()), problem.ErrUnavailable)
}
