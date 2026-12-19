package send_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
)

func TestSendWaitsForAnExitingRunnerToLeaveThenSeesNoLiveTUI(t *testing.T) {
	w := world.New(t, "claude")
	_, ok := w.Live.MarkExiting(world.RunnerOne, exit.Stopped)
	require.True(t, ok)
	type outcome struct {
		got submission.Submission
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		got, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)
		done <- outcome{got, err}
	}()

	w.Live.Remove(world.RunnerOne)
	result := <-done

	require.ErrorIs(t, result.err, refusal.ErrSessionUnavailable)
	assert.Empty(t, w.Spawner.Inputs)
}

func TestSendGivesUpOnAnExitingRunnerWhenItsContextEnds(t *testing.T) {
	w := world.New(t, "claude")
	_, ok := w.Live.MarkExiting(world.RunnerOne, exit.Stopped)
	require.True(t, ok)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := w.Prompt.Send(ctx, world.ThreadID, "hello", world.RequestA)

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, w.Spawner.Inputs)
}
