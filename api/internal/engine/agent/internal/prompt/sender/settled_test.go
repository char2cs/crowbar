package sender_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSenderSend_WaitsForAnExitingRunnerToLeaveThenSeesNoLiveTUI(t *testing.T) {
	f := newFlow()
	f.exiting = 1

	_, err := send(t, f, "hello")

	require.ErrorIs(t, err, submission.ErrSessionUnavailable)
	assert.Equal(t, 1, f.awaited)
	assert.Empty(t, f.launched)
}

func TestSenderSend_GivesUpOnAnExitingRunnerWhenItsContextEnds(t *testing.T) {
	f := newFlow()
	f.exiting = 1
	f.awaitErr = context.Canceled

	_, err := send(t, f, "hello")

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, f.launched)
}
