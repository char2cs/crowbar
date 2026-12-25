package provisioning_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/provisioning"
)

func TestBackground_CancelReachesWorkThatOutlivedItsRequest(t *testing.T) {
	background := provisioning.NewBackground()
	request, answered := context.WithCancel(t.Context())
	started := make(chan struct{})
	ended := make(chan error, 1)
	background.Run(request, func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		ended <- ctx.Err()
	})
	<-started
	answered()
	assert.Empty(t, ended)

	background.Cancel()
	background.Wait(t.Context())

	require.ErrorIs(t, <-ended, context.Canceled)
}

func TestBackground_WorkRunAfterCancelIsAlreadyCancelled(t *testing.T) {
	background := provisioning.NewBackground()
	background.Cancel()
	ended := make(chan error, 1)

	background.Run(t.Context(), func(ctx context.Context) { ended <- ctx.Err() })
	background.Wait(t.Context())

	require.ErrorIs(t, <-ended, context.Canceled)
}

func TestBackground_WaitGivesUpAtItsDeadline(t *testing.T) {
	background := provisioning.NewBackground()
	release := make(chan struct{})
	ended := make(chan struct{})
	background.Run(t.Context(), func(context.Context) {
		defer close(ended)
		<-release
	})
	shutdown, deadline := context.WithCancel(t.Context())
	deadline()

	background.Wait(shutdown)

	assert.Empty(t, ended)
	close(release)
	<-ended
}
