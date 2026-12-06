package partition_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition"
)

func keyA() partition.Key {
	return partition.Key{Subscriber: "git", Target: "folder-a"}
}

func keyB() partition.Key {
	return partition.Key{Subscriber: "git", Target: "folder-b"}
}

var errSink = errors.New("sink down")

type fakeClock struct {
	mu     sync.Mutex
	timers []chan time.Time
	waited chan time.Duration
}

func newFakeClock() *fakeClock {
	return &fakeClock{waited: make(chan time.Duration, 8)}
}

func (c *fakeClock) After(
	d time.Duration,
) (
	timer <-chan time.Time,
) {
	fire := make(chan time.Time, 1)
	c.mu.Lock()
	c.timers = append(c.timers, fire)
	c.mu.Unlock()
	c.waited <- d
	return fire
}

func (c *fakeClock) fire() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.timers[0] <- time.Time{}
	c.timers = c.timers[1:]
}

type deadEvent struct {
	key partition.Key
	id  string
}

type fakeSink struct {
	dead chan deadEvent
	err  error
}

func (s *fakeSink) Dead(
	_ context.Context,
	key partition.Key,
	id string,
) error {
	if s.err != nil {
		return s.err
	}
	s.dead <- deadEvent{key: key, id: id}
	return nil
}

func newSink() *fakeSink {
	return &fakeSink{dead: make(chan deadEvent, 8)}
}

type running struct {
	cancel context.CancelFunc
	done   chan error
}

func start(
	t *testing.T,
	d *partition.Dispatcher[string],
) running {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- d.Run(ctx) }()
	t.Cleanup(cancel)
	return running{cancel: cancel, done: done}
}

func (r running) stop(
	t *testing.T,
) {
	t.Helper()
	r.cancel()
	require.ErrorIs(t, <-r.done, context.Canceled)
}

func TestDispatcherOrdersWithinPartitionAndRunsPartitionsInParallel(t *testing.T) {
	releaseA := make(chan struct{})
	handled := make(chan deadEvent, 4)
	handler := func(
		_ context.Context,
		key partition.Key,
		id string,
	) partition.Outcome {
		if id == "a1" {
			<-releaseA
		}
		handled <- deadEvent{key: key, id: id}
		return partition.Acknowledged
	}
	d := partition.NewDispatcher(handler, newSink(), newFakeClock())
	run := start(t, d)

	d.Submit(keyA(), "a1")
	d.Submit(keyA(), "a2")
	d.Submit(keyB(), "b1")
	d.Submit(keyB(), "b2")

	require.Equal(t, deadEvent{key: keyB(), id: "b1"}, <-handled)
	require.Equal(t, deadEvent{key: keyB(), id: "b2"}, <-handled)
	close(releaseA)
	require.Equal(t, deadEvent{key: keyA(), id: "a1"}, <-handled)
	require.Equal(t, deadEvent{key: keyA(), id: "a2"}, <-handled)
	run.stop(t)
}

type flaky struct {
	mu       sync.Mutex
	failures int
	handled  chan string
}

func (f *flaky) handle(
	_ context.Context,
	_ partition.Key,
	id string,
) partition.Outcome {
	f.mu.Lock()
	defer f.mu.Unlock()
	if id == "bad" && f.failures > 0 {
		f.failures--
		return partition.Failed
	}
	f.handled <- id
	return partition.Acknowledged
}

func fireAll(
	t *testing.T,
	clock *fakeClock,
	want []time.Duration,
) {
	t.Helper()
	for _, d := range want {
		require.Equal(t, d, <-clock.waited)
		clock.fire()
	}
}

func TestDispatcherAcknowledgesAfterRetries(t *testing.T) {
	clock := newFakeClock()
	f := &flaky{failures: 2, handled: make(chan string, 4)}
	d := partition.NewDispatcher(f.handle, newSink(), clock)
	run := start(t, d)

	d.Submit(keyA(), "bad")
	d.Submit(keyA(), "next")
	fireAll(t, clock, []time.Duration{time.Second, 5 * time.Second})

	require.Equal(t, "bad", <-f.handled)
	require.Equal(t, "next", <-f.handled)
	run.stop(t)
}

func TestDispatcherDeadLettersAfterFiveAttemptsAndContinuesPartition(t *testing.T) {
	clock := newFakeClock()
	sink := newSink()
	f := &flaky{failures: 5, handled: make(chan string, 4)}
	d := partition.NewDispatcher(f.handle, sink, clock)
	run := start(t, d)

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

func TestDispatcherFailingPartitionDoesNotBlockOthers(t *testing.T) {
	clock := newFakeClock()
	handled := make(chan string, 4)
	handler := func(
		_ context.Context,
		key partition.Key,
		id string,
	) partition.Outcome {
		if key == keyA() {
			return partition.Failed
		}
		handled <- id
		return partition.Acknowledged
	}
	d := partition.NewDispatcher(handler, newSink(), clock)
	run := start(t, d)

	d.Submit(keyA(), "a1")
	require.Equal(t, time.Second, <-clock.waited)
	d.Submit(keyB(), "b1")

	require.Equal(t, "b1", <-handled)
	run.stop(t)
}

func TestDispatcherStopsWhileWaitingForRetry(t *testing.T) {
	clock := newFakeClock()
	handler := func(
		_ context.Context,
		_ partition.Key,
		_ string,
	) partition.Outcome {
		return partition.Failed
	}
	d := partition.NewDispatcher(handler, newSink(), clock)
	run := start(t, d)

	d.Submit(keyA(), "a1")
	<-clock.waited

	run.stop(t)
}

func TestDispatcherReturnsSinkFailure(t *testing.T) {
	clock := newFakeClock()
	sink := newSink()
	sink.err = errSink
	handler := func(
		_ context.Context,
		_ partition.Key,
		_ string,
	) partition.Outcome {
		return partition.Failed
	}
	d := partition.NewDispatcher(handler, sink, clock)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() { done <- d.Run(ctx) }()

	d.Submit(keyA(), "a1")
	for range 4 {
		<-clock.waited
		clock.fire()
	}

	require.ErrorIs(t, <-done, errSink)
}
