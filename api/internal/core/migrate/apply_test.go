package migrate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const runIDShape = `^\d{8}T\d{6}\.\d{9}Z$`

func TestRun_InLayoutStepRunsOnceAcrossBoots(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0))
	var order []int
	first := b.begin()
	require.NoError(t, first.RunPreOpen(ctx, tracing(&order, 1)))
	require.NoError(t, first.Close())

	second := b.begin()
	require.NoError(t, second.RunPreOpen(ctx, tracing(&order, 1)))

	assert.Equal(t, []int{1}, order)
	done := ofKind(b.records(), kindStepDone)
	require.Len(t, done, 1)
	assert.Equal(t, outcomeApplied, done[0].Outcome)
}

func TestRun_BumpStepWritesLayoutAndIsNotRerun(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0), newStep(2, "b", PreOpen, 0, 1))
	var order []int
	impls := tracing(&order, 1, 2)
	layoutInVerify := -1
	bump := impls[2]
	bump.Verify = func(
		context.Context,
		Env,
	) error {
		layoutInVerify = b.layout()
		return nil
	}
	impls[2] = bump
	s := b.begin()

	require.NoError(t, s.RunPreOpen(ctx, impls))

	assert.Equal(t, 0, layoutInVerify, "LAYOUT moves only after Verify passed")
	assert.Equal(t, 1, b.layout())
	assert.Len(t, ofKind(b.records(), kindStepDone), 2)
	require.NoError(t, s.Close())

	require.NoError(t, b.begin().RunPreOpen(ctx, impls))
	assert.Equal(t, []int{1, 2}, order, "a second boot runs nothing")
	assert.Equal(t, 1, b.layout())
}

func TestRun_PhasesAndOrder(t *testing.T) {
	ctx := context.Background()
	b := newBench(t,
		newStep(1, "one", PreOpen, 0, 0),
		newStep(2, "two", PreOpen, 0, 1),
		newStep(3, "three", PreOpen, 1, 1),
		newStep(4, "four", PostOpen, 1, 1),
		newStep(5, "five", PostOpen, 1, 1),
	)
	var order []int
	impls := tracing(&order, 1, 2, 3, 4, 5)
	s := b.begin()

	require.NoError(t, s.RunPreOpen(ctx, impls))
	assert.Equal(t, []int{1, 2, 3}, order, "post-open waits for RunPostOpen")
	assert.NotContains(t, b.kinds(), kindRunEnd, "the run stays open for the post-open steps")

	require.NoError(t, s.RunPostOpen(ctx, impls))
	assert.Equal(t, []int{1, 2, 3, 4, 5}, order)
	records := b.records()
	assert.Len(t, ofKind(records, kindRunStart), 1, "one run per boot")
	assert.Equal(t, kindRunEnd, records[len(records)-1].Kind)
}

func TestRun_RecordsTheWholeRun(t *testing.T) {
	ctx := context.Background()
	b := newBench(t,
		newStep(1, "one", PreOpen, 0, 0),
		newStep(2, "two", PreOpen, 0, 1),
		newStep(3, "three", PostOpen, 1, 1),
	)
	impls := healthy(1, 2, 3)
	impls[1] = impl(func(cp *Checkpoints) (
		Counts,
		error,
	) {
		return Counts{"extra": 2}, cp.Mark("k", Counts{"n": 1})
	})
	impls[3] = impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		return Counts{"post": 5}, nil
	})
	s := b.begin()

	require.NoError(t, s.RunPreOpen(ctx, impls))
	require.NoError(t, s.RunPostOpen(ctx, impls))

	records := b.records()
	assert.Equal(t, []string{
		kindRunStart,
		kindStepStart, kindCheckpoint, kindStepDone,
		kindStepStart, kindStepDone,
		kindStepStart, kindStepDone,
		kindRunEnd,
	}, kindsOf(records))
	start, end := records[0], records[len(records)-1]
	assert.Regexp(t, runIDShape, start.Run)
	assert.True(t, singleSegment(start.Run), "the run id names the backup directory")
	assert.Equal(t, "v-test", start.Version)
	assert.Equal(t, []int{1, 2, 3}, start.Pending)
	assert.Equal(t, 0, layoutOf(start.From))
	for _, r := range records {
		assert.Equal(t, start.Run, r.Run)
	}
	done := ofKind(records, kindStepDone)
	assert.Equal(t, Counts{"n": 1, "extra": 2}, done[0].Counts)
	assert.Equal(t, "pre-open", done[0].Phase)
	assert.Equal(t, "post-open", done[2].Phase)
	assert.Equal(t, outcomeCompleted, end.Outcome)
	assert.Equal(t, 1, layoutOf(end.To))
	assert.Equal(t, Counts{"n": 1, "extra": 2, "post": 5}, end.Counts)
}

func TestRun_ResumesFromCheckpoints(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "work", PreOpen, 0, 0))
	failing := Impls{1: impl(func(cp *Checkpoints) (
		Counts,
		error,
	) {
		require.NoError(t, cp.Mark("a", Counts{"files": 1}))
		require.NoError(t, cp.Mark("b", Counts{"files": 2}))
		return nil, errors.New("boom")
	})}
	s := b.begin()
	require.Error(t, s.RunPreOpen(ctx, failing))
	require.NoError(t, s.Close())

	var worked []string
	var sawA, sawB bool
	resumed := Impls{1: impl(func(cp *Checkpoints) (
		Counts,
		error,
	) {
		sawA, sawB = cp.Done("a"), cp.Done("b")
		worked = markUndone(t, cp, []string{"a", "b", "c"})
		return Counts{"skipped": 7}, nil
	})}
	require.NoError(t, b.begin().RunPreOpen(ctx, resumed))

	assert.True(t, sawA)
	assert.True(t, sawB)
	assert.Equal(t, []string{"c"}, worked)
	done := ofKind(b.records(), kindStepDone)
	require.Len(t, done, 1)
	assert.Equal(t, Counts{"files": 7, "skipped": 7}, done[0].Counts, "marks from every attempt plus what Apply returned")
}

func TestRun_AnImplementationNoStepOwnsIsAnError(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0))
	var order []int
	s := b.begin()

	err := s.RunPreOpen(ctx, tracing(&order, 1, 9))

	require.ErrorContains(t, err, "unknown implementation")
	require.ErrorContains(t, err, "9")
	assert.Nil(t, s.Halt(), "a wiring mistake is not a halt")
	assert.Empty(t, order)
}

func TestRun_PostOpenWaitsForPendingPreOpenSteps(t *testing.T) {
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0), newStep(2, "b", PostOpen, 0, 0))
	var order []int
	s := b.begin()

	err := s.RunPostOpen(context.Background(), tracing(&order, 1, 2))

	require.ErrorContains(t, err, "pre-open")
	assert.Nil(t, s.Halt())
	assert.Empty(t, order)
	assert.NoDirExists(t, b.home.MigrateDir())
}

func TestRun_AClosingRecordThatFailsDoesNotUndoTheMigration(t *testing.T) {
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0))
	var logs bytes.Buffer
	b.log = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn}))
	var s *Session
	tick := tickingClock()
	b.clock = func() time.Time {
		if runFinished(s) {
			require.NoError(t, s.led.Close())
		}
		return tick()
	}
	s = b.begin()
	var order []int

	require.NoError(t, s.RunPreOpen(context.Background(), tracing(&order, 1)))

	assert.Nil(t, s.Halt())
	assert.Contains(t, logs.String(), "could not be closed")
	assert.Equal(t, []string{kindRunStart, kindStepStart, kindStepDone}, b.kinds())
	require.NoError(t, s.Close())

	require.NoError(t, b.begin().RunPreOpen(context.Background(), tracing(&order, 1)))
	assert.Equal(t, []int{1}, order, "the finished step is not run again")
	records := b.records()
	assert.Equal(t, []string{kindRunStart, kindStepStart, kindStepDone, kindRunEnd}, kindsOf(records))
	assert.Equal(t, outcomeCompleted, records[3].Outcome, "the next boot sees every step done and closes the run as completed")
}

func TestRun_TheRunStartsInPreOpenEvenWhenOnlyPostOpenIsPending(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "late", PostOpen, 0, 0))
	var order []int
	impls := tracing(&order, 1)
	s := b.begin()

	require.NoError(t, s.RunPreOpen(ctx, impls))

	records := b.records()
	assert.Equal(t, []string{kindRunStart}, kindsOf(records), "preflight and backup must be able to precede the stores opening")
	assert.Equal(t, []int{1}, records[0].Pending)
	assert.Empty(t, order)

	require.NoError(t, s.RunPostOpen(ctx, impls))
	assert.Equal(t, []int{1}, order)
	assert.Equal(t, []string{kindRunStart, kindStepStart, kindStepDone, kindRunEnd}, b.kinds())
}

func TestRun_PostOpenNeedsTheRunPreOpenStarted(t *testing.T) {
	b := newBench(t, newStep(1, "late", PostOpen, 0, 0))
	var order []int
	s := b.begin()

	err := s.RunPostOpen(context.Background(), tracing(&order, 1))

	require.ErrorContains(t, err, "RunPreOpen")
	assert.Nil(t, s.Halt())
	assert.Empty(t, order)
	assert.NoDirExists(t, b.home.MigrateDir())
}

func TestRun_CancelledContextStopsBetweenStepsWithoutAHalt(t *testing.T) {
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0), newStep(2, "b", PreOpen, 0, 0))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var order []int
	impls := tracing(&order, 1, 2)
	one := impls[1]
	impls[1] = impl(func(cp *Checkpoints) (
		Counts,
		error,
	) {
		cancel()
		return one.Apply(ctx, Env{}, cp)
	})
	s := b.begin()

	err := s.RunPreOpen(ctx, impls)

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, s.Halt(), "an interruption is not a failure")
	assert.Equal(t, []int{1}, order)
	records := b.records()
	assert.Equal(t, []string{kindRunStart, kindStepStart, kindStepDone, kindRunEnd}, kindsOf(records))
	assert.Equal(t, outcomeInterrupted, records[3].Outcome)
	require.NoError(t, s.Close())

	require.NoError(t, b.begin().RunPreOpen(context.Background(), impls))
	assert.Equal(t, []int{1, 2}, order, "the next boot resumes where the run stopped")
}

func TestRun_ContextCancelledBeforeTheFirstStepEndsTheRunInterrupted(t *testing.T) {
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var order []int
	s := b.begin()

	err := s.RunPreOpen(ctx, tracing(&order, 1))

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, s.Halt())
	assert.Empty(t, order)
	records := b.records()
	assert.Equal(t, []string{kindRunStart, kindRunEnd}, kindsOf(records))
	assert.Equal(t, outcomeInterrupted, records[1].Outcome)
	assert.Equal(t, records[0].Run, records[1].Run)
}

func TestProgress_ReportsThePhaseAndStep(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0), newStep(2, "b", PostOpen, 0, 0))
	s := b.begin()
	assert.Equal(t, Progress{}, s.Progress())
	entered, release := make(chan struct{}), make(chan struct{})
	impls := healthy(1)
	impls[1] = impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		close(entered)
		<-release
		return nil, nil
	})
	var inPostOpen Progress
	impls[2] = impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		inPostOpen = s.Progress()
		return nil, nil
	})
	done := make(chan error, 1)
	go func() {
		done <- s.RunPreOpen(ctx, impls)
	}()

	select {
	case <-entered:
	case err := <-done:
		require.FailNow(t, "RunPreOpen returned before step 1 ran", "%v", err)
	}
	assert.Equal(t, Progress{Phase: PreOpen, Step: ID{Number: 1, Name: "a"}, Index: 1, Total: 2}, s.Progress())
	close(release)
	require.NoError(t, <-done)

	require.NoError(t, s.RunPostOpen(ctx, impls))
	assert.Equal(t, Progress{Phase: PostOpen, Step: ID{Number: 2, Name: "b"}, Index: 2, Total: 2}, inPostOpen)
}

func TestRun_CancelledContextIsInterruptedNotHalted(t *testing.T) {
	b := newBench(t, newStep(1, "a", PreOpen, 0, 1))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	marked := make(chan struct{})
	interruptible := Impls{1: {Apply: func(
		ctx context.Context,
		_ Env,
		cp *Checkpoints,
	) (
		Counts,
		error,
	) {
		if err := cp.Mark("a", Counts{"files": 1}); err != nil {
			return nil, err
		}
		close(marked)
		<-ctx.Done()
		return nil, fmt.Errorf("walk: %w", ctx.Err())
	}}}
	s := b.begin()
	done := make(chan error, 1)
	go func() {
		done <- s.RunPreOpen(ctx, interruptible)
	}()
	select {
	case <-marked:
	case err := <-done:
		require.FailNow(t, "RunPreOpen returned before step 1 marked its work", "%v", err)
	}

	cancel()
	err := <-done

	require.ErrorIs(t, err, context.Canceled)
	var h *Halt
	assert.NotErrorAs(t, err, &h, "an interruption is not a halt")
	assert.Nil(t, s.Halt())
	records := b.records()
	assert.Equal(t, []string{kindRunStart, kindStepStart, kindCheckpoint, kindRunEnd}, kindsOf(records))
	assert.Equal(t, outcomeInterrupted, records[3].Outcome)
	assert.NoFileExists(t, b.home.LayoutFile(), "an interrupted bump leaves LAYOUT alone")
	require.NoError(t, s.Close())

	var sawA bool
	resumed := Impls{1: impl(func(cp *Checkpoints) (
		Counts,
		error,
	) {
		sawA = cp.Done("a")
		return nil, nil
	})}
	require.NoError(t, b.begin().RunPreOpen(context.Background(), resumed))
	assert.True(t, sawA, "the next boot resumes from the checkpoint")
	assert.Equal(t, 1, b.layout())
}

func TestRun_InterruptionIsToldFromFailureByTheErrorNotJustTheContext(t *testing.T) {
	tests := []struct {
		name   string
		stop   func(ctx context.Context, cancel context.CancelFunc) error
		verify func(*testing.T, *bench, *Session, error)
	}{
		{
			name: "the context's own error",
			stop: func(
				ctx context.Context,
				cancel context.CancelFunc,
			) error {
				cancel()
				return ctx.Err()
			},
			verify: requireInterrupted,
		},
		{
			name: "the context's error wrapped",
			stop: func(
				ctx context.Context,
				cancel context.CancelFunc,
			) error {
				cancel()
				return fmt.Errorf("copy: %w", ctx.Err())
			},
			verify: requireInterrupted,
		},
		{
			name: "an unrelated failure while the context is cancelled",
			stop: func(
				_ context.Context,
				cancel context.CancelFunc,
			) error {
				cancel()
				return errors.New("disk exploded")
			},
			verify: requireFailed,
		},
		{
			name: "the context's error while the context is alive",
			stop: func(
				context.Context,
				context.CancelFunc,
			) error {
				return context.Canceled
			},
			verify: requireFailed,
		},
	}
	for _, tc := range tests {
		runStoppedEverywhere(t, tc.name, tc.stop, tc.verify)
	}
}

func stoppingAt(
	where string,
	stop func(context.Context, context.CancelFunc) error,
	cancel context.CancelFunc,
) (
	step Step,
	impls Impls,
) {
	step = newStep(1, "a", PreOpen, 0, 0)
	impls = Impls{1: {Apply: func(
		context.Context,
		Env,
		*Checkpoints,
	) (
		Counts,
		error,
	) {
		return nil, nil
	}}}
	switch where {
	case "plan":
		step.Plan = func(
			ctx context.Context,
			_ Env,
		) (
			Plan,
			error,
		) {
			return Plan{}, stop(ctx, cancel)
		}
	case "apply":
		impls[1] = Impl{Apply: func(
			ctx context.Context,
			_ Env,
			_ *Checkpoints,
		) (
			Counts,
			error,
		) {
			return nil, stop(ctx, cancel)
		}}
	case "verify":
		impls[1] = Impl{Apply: impls[1].Apply, Verify: func(
			ctx context.Context,
			_ Env,
		) error {
			return stop(ctx, cancel)
		}}
	}
	return step, impls
}

func markUndone(
	t *testing.T,
	cp *Checkpoints,
	keys []string,
) (
	worked []string,
) {
	t.Helper()
	for _, key := range keys {
		if cp.Done(key) {
			continue
		}
		worked = append(worked, key)
		require.NoError(t, cp.Mark(key, Counts{"files": 4}))
	}
	return worked
}

func runFinished(
	s *Session,
) bool {
	if s == nil || s.run == nil {
		return false
	}
	return s.run.done == s.run.total
}

func requireInterrupted(
	t *testing.T,
	b *bench,
	s *Session,
	err error,
) {
	t.Helper()
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, s.Halt())
	last := b.records()[len(b.records())-1]
	assert.Equal(t, outcomeInterrupted, last.Outcome)
	assert.Empty(t, ofKind(b.records(), kindStepFail))
}

func requireFailed(
	t *testing.T,
	b *bench,
	s *Session,
	err error,
) {
	t.Helper()
	require.NotNil(t, s.Halt())
	assert.Same(t, s.Halt(), halted(t, err))
	assert.Equal(t, outcomeFailed, b.records()[len(b.records())-1].Outcome)
}

func runStoppedEverywhere(
	t *testing.T,
	name string,
	stop func(context.Context, context.CancelFunc) error,
	verify func(*testing.T, *bench, *Session, error),
) {
	t.Helper()
	for _, where := range []string{"plan", "apply", "verify"} {
		t.Run(name+" in "+where, func(t *testing.T) {
			runStopped(t, where, stop, verify)
		})
	}
}

func runStopped(
	t *testing.T,
	where string,
	stop func(context.Context, context.CancelFunc) error,
	verify func(*testing.T, *bench, *Session, error),
) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	step, impls := stoppingAt(where, stop, cancel)
	b := newBench(t, step)
	s := b.begin()

	verify(t, b, s, s.RunPreOpen(ctx, impls))
}
