package partition_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDispatcherDeadLettersAfterFiveAttemptsAndContinuesPartition(t *testing.T) {
	clock := newFakeClock()
	sink := newSink()
	f := &flaky{failures: 5, handled: make(chan string, 4)}
	d, run := start(t, f.handle, sink, clock)

	d.Submit(keyA(), "bad")
	d.Submit(keyA(), "next")
	fireAll(t, clock, []time.Duration{
		time.Second,
		5 * time.Second,
		30 * time.Second,
		5 * time.Minute,
	})

	require.Equal(t, deadEvent{key: keyA(), id: "bad"}, <-sink.dead)
	require.Equal(t, "next", <-f.handled)
	run.stop(t)
}
