package continuation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestDisableAnswersOnlyThatExtensionsWaitsWithItsName(t *testing.T) {
	clock := newFakeClock()
	table := continuation.New(clock)
	gitWait := table.Pending(git, timeout, nil, topic)
	otherWait := table.Pending(other, timeout, nil, topic)
	table.Disable(git, "Git")
	_, err := table.Await(context.Background(), gitWait, timeout)
	require.ErrorIs(t, err, continuation.ErrOff)
	require.EqualError(t, err, "Git is off")
	require.Equal(t, []string{otherWait}, table.List(other, topic))
}

func TestShutdownEndsEveryParkedCallWithARetryableError(t *testing.T) {
	table := continuation.New(newFakeClock())
	ids := []string{table.Pending(git, timeout, nil, topic), table.Pending(other, timeout, nil, topic)}
	table.Shutdown()
	for _, id := range ids {
		_, err := table.Await(context.Background(), id, timeout)
		require.ErrorIs(t, err, fault.ErrUnavailable)
	}
}
