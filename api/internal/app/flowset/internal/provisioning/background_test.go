package provisioning_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/provisioning"
)

func TestBackground_CancelReachesWorkThatOutlivedItsRequest(t *testing.T) {
	background := provisioning.NewBackground(untracked)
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
	background := provisioning.NewBackground(untracked)
	background.Cancel()
	ended := make(chan error, 1)

	background.Run(t.Context(), func(ctx context.Context) { ended <- ctx.Err() })
	background.Wait(t.Context())

	require.ErrorIs(t, <-ended, context.Canceled)
}

func TestBackground_WaitGivesUpAtItsDeadline(t *testing.T) {
	background := provisioning.NewBackground(untracked)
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

func TestBackground_FinishDoesNotBeginWorkNobodyCanWaitFor(t *testing.T) {
	stopped := provisioning.NewBackground(untracked)
	stopped.Cancel()
	gone, leave := context.WithCancel(t.Context())
	leave()
	tests := map[string]struct {
		background *provisioning.Background
		request    context.Context
	}{
		"its request has ended":  {background: provisioning.NewBackground(untracked), request: gone},
		"the daemon has stopped": {background: stopped, request: t.Context()},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			begun := false

			err := tt.background.Finish(tt.request, func(context.Context) error {
				begun = true
				return nil
			})

			require.ErrorIs(t, err, context.Canceled)
			assert.False(t, begun)
		})
	}
}

func untracked() (
	done func(),
) {
	return func() {}
}

func TestBackground_TracksEachRunUntilItsWorkEnds(t *testing.T) {
	open := 0
	background := provisioning.NewBackground(func() func() {
		open++
		return func() { open-- }
	})
	release := make(chan struct{})

	background.Serve(t.Context(), func(context.Context) { <-release })
	assert.Zero(t, open)
	background.Run(t.Context(), func(context.Context) { <-release })
	assert.Equal(t, 1, open)

	close(release)
	background.Wait(t.Context())
	assert.Zero(t, open)
}
