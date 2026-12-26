package presence_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"
)

func TestLiveBackgroundStopCancelsAndWaits(t *testing.T) {
	background := presence.NewBackground()
	started := make(chan struct{})
	finished := make(chan error, 1)
	background.Run(context.Background(), func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		finished <- ctx.Err()
	})
	<-started
	background.Stop()
	require.ErrorIs(t, <-finished, context.Canceled)
}

func TestLiveBackgroundOutlivesParent(t *testing.T) {
	background := presence.NewBackground()
	parent, cancel := context.WithCancel(context.Background())
	cancel()
	seen := make(chan error, 1)
	release := make(chan struct{})
	background.Run(parent, func(ctx context.Context) {
		<-release
		seen <- ctx.Err()
	})
	close(release)
	require.NoError(t, <-seen)
	background.Stop()
}

func TestLiveBackgroundRunAfterStopIsCanceled(t *testing.T) {
	background := presence.NewBackground()
	background.Stop()
	seen := make(chan error, 1)
	background.Run(context.Background(), func(ctx context.Context) { seen <- ctx.Err() })
	require.ErrorIs(t, <-seen, context.Canceled)
	background.Stop()
}
