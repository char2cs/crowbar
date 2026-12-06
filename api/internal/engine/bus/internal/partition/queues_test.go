package partition_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition"
)

func TestDispatcherDeliversKeyResubmittedAfterQueueDrained(t *testing.T) {
	handled := make(chan string, 4)
	handler := func(
		_ context.Context,
		_ partition.Key,
		id string,
	) partition.Outcome {
		handled <- id
		return partition.Acknowledged
	}
	d, run := start(t, handler, newSink(), newFakeClock())

	d.Submit(keyA(), "first")
	require.Equal(t, "first", <-handled)
	d.Submit(keyA(), "second")
	require.Equal(t, "second", <-handled)
	run.stop(t)
}
