package session

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/go-sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const runIDShape = `^\d{8}T\d{6}\.\d{9}Z$`

func TestRun_InLayoutStepRunsOnceAcrossBoots(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	var order []int
	first := b.begin()
	require.NoError(t, first.RunPreOpen(ctx, tracing(&order, 1)))
	require.NoError(t, first.Close())

	second := b.begin()
	require.NoError(t, second.RunPreOpen(ctx, tracing(&order, 1)))

	assert.Equal(t, []int{1}, order)
	done := ofKind(b.records(), ledger.KindStepDone)
	require.Len(t, done, 1)
	assert.Equal(t, ledger.OutcomeApplied, done[0].Outcome)
}

func TestRun_BumpStepWritesLayoutAndIsNotRerun(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0), newStep(2, "b", step.PreOpen, 0, 1))
	var order []int
	impls := tracing(&order, 1, 2)
	layoutInVerify := -1
	bump := impls[2]
	bump.Verify = func(
		context.Context,
		step.Env,
	) error {
		layoutInVerify = b.layout()
		return nil
	}
	impls[2] = bump
	s := b.begin()

	require.NoError(t, s.RunPreOpen(ctx, impls))

	assert.Equal(t, 0, layoutInVerify, "LAYOUT moves only after Verify passed")
	assert.Equal(t, 1, b.layout())
	assert.Len(t, ofKind(b.records(), ledger.KindStepDone), 2)
	require.NoError(t, s.Close())

	require.NoError(t, b.begin().RunPreOpen(ctx, impls))
	assert.Equal(t, []int{1, 2}, order, "a second boot runs nothing")
	assert.Equal(t, 1, b.layout())
}

func TestRun_PhasesAndOrder(t *testing.T) {
	ctx := context.Background()
	b := newBench(t,
		newStep(1, "one", step.PreOpen, 0, 0),
		newStep(2, "two", step.PreOpen, 0, 1),
		newStep(3, "three", step.PreOpen, 1, 1),
		newStep(4, "four", step.PostOpen, 1, 1),
		newStep(5, "five", step.PostOpen, 1, 1),
	)
	var order []int
	impls := tracing(&order, 1, 2, 3, 4, 5)
	s := b.begin()

	require.NoError(t, s.RunPreOpen(ctx, impls))
	assert.Equal(t, []int{1, 2, 3}, order, "post-open waits for RunPostOpen")
	assert.NotContains(t, b.kinds(), ledger.KindRunEnd, "the run stays open for the post-open steps")

	require.NoError(t, s.RunPostOpen(ctx, impls))
	assert.Equal(t, []int{1, 2, 3, 4, 5}, order)
	records := b.records()
	assert.Len(t, ofKind(records, ledger.KindRunStart), 1, "one run per boot")
	assert.Equal(t, ledger.KindRunEnd, records[len(records)-1].Kind)
}

func TestRun_RecordsTheWholeRun(t *testing.T) {
	ctx := context.Background()
	b := newBench(t,
		newStep(1, "one", step.PreOpen, 0, 0),
		newStep(2, "two", step.PreOpen, 0, 1),
		newStep(3, "three", step.PostOpen, 1, 1),
	)
	impls := healthy(1, 2, 3)
	impls[1] = implOf(func(cp *savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		return tally.Counts{"extra": 2}, cp.Mark("k", tally.Counts{"n": 1})
	})
	impls[3] = implOf(func(*savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		return tally.Counts{"post": 5}, nil
	})
	s := b.begin()

	require.NoError(t, s.RunPreOpen(ctx, impls))
	require.NoError(t, s.RunPostOpen(ctx, impls))

	records := b.records()
	assert.Equal(t, []string{
		ledger.KindRunStart,
		ledger.KindStepStart, ledger.KindCheckpoint, ledger.KindStepDone,
		ledger.KindStepStart, ledger.KindStepDone,
		ledger.KindStepStart, ledger.KindStepDone,
		ledger.KindRunEnd,
	}, kindsOf(records))
	start, end := records[0], records[len(records)-1]
	assert.Regexp(t, runIDShape, start.Run)
	assert.Equal(t, filepath.Base(start.Run), start.Run, "the run id names the backup directory")
	assert.Equal(t, "v-test", start.Version)
	assert.Equal(t, []int{1, 2, 3}, start.Pending)
	assert.Equal(t, 0, ledger.LayoutOf(start.From))
	for _, r := range records {
		assert.Equal(t, start.Run, r.Run)
	}
	done := ofKind(records, ledger.KindStepDone)
	assert.Equal(t, tally.Counts{"n": 1, "extra": 2}, done[0].Counts)
	assert.Equal(t, "pre-open", done[0].Phase)
	assert.Equal(t, "post-open", done[2].Phase)
	assert.Equal(t, ledger.OutcomeCompleted, end.Outcome)
	assert.Equal(t, 1, ledger.LayoutOf(end.To))
	assert.Equal(t, tally.Counts{"n": 1, "extra": 2, "post": 5}, end.Counts)
}

func TestRun_ResumesFromCheckpoints(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "work", step.PreOpen, 0, 0))
	failing := apply.Routines{1: implOf(func(cp *savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		require.NoError(t, cp.Mark("a", tally.Counts{"files": 1}))
		require.NoError(t, cp.Mark("b", tally.Counts{"files": 2}))
		return nil, errors.New("boom")
	})}
	s := b.begin()
	require.Error(t, s.RunPreOpen(ctx, failing))
	require.NoError(t, s.Close())

	var worked []string
	var sawA, sawB bool
	resumed := apply.Routines{1: implOf(func(cp *savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		sawA, sawB = cp.Done("a"), cp.Done("b")
		worked = markUndone(t, cp, []string{"a", "b", "c"})
		return tally.Counts{"skipped": 7}, nil
	})}
	require.NoError(t, b.begin().RunPreOpen(ctx, resumed))

	assert.True(t, sawA)
	assert.True(t, sawB)
	assert.Equal(t, []string{"c"}, worked)
	done := ofKind(b.records(), ledger.KindStepDone)
	require.Len(t, done, 1)
	assert.Equal(t, tally.Counts{"files": 7, "skipped": 7}, done[0].Counts, "marks from every attempt plus what Apply returned")
}

func TestRun_AnImplementationNoStepOwnsIsAnError(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	var order []int
	s := b.begin()

	err := s.RunPreOpen(ctx, tracing(&order, 1, 9))

	require.ErrorContains(t, err, "unknown implementation")
	require.ErrorContains(t, err, "9")
	assert.Nil(t, s.Halt(), "a wiring mistake is not a halt")
	assert.Empty(t, order)
}

func TestRun_PostOpenWaitsForPendingPreOpenSteps(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0), newStep(2, "b", step.PostOpen, 0, 0))
	var order []int
	s := b.begin()

	err := s.RunPostOpen(context.Background(), tracing(&order, 1, 2))

	require.ErrorContains(t, err, "pre-open")
	assert.Nil(t, s.Halt())
	assert.Empty(t, order)
	assert.NoDirExists(t, b.home.MigrateDir())
}

func TestRun_AClosingRecordThatFailsDoesNotUndoTheMigration(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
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
	assert.Equal(t, []string{ledger.KindRunStart, ledger.KindStepStart, ledger.KindStepDone}, b.kinds())
	require.NoError(t, s.Close())

	require.NoError(t, b.begin().RunPreOpen(context.Background(), tracing(&order, 1)))
	assert.Equal(t, []int{1}, order, "the finished step is not run again")
	records := b.records()
	assert.Equal(t, []string{ledger.KindRunStart, ledger.KindStepStart, ledger.KindStepDone, ledger.KindRunEnd}, kindsOf(records))
	assert.Equal(t, ledger.OutcomeCompleted, records[3].Outcome, "the next boot sees every step done and closes the run as completed")
}

func TestRun_TheRunStartsInPreOpenEvenWhenOnlyPostOpenIsPending(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "late", step.PostOpen, 0, 0))
	var order []int
	impls := tracing(&order, 1)
	s := b.begin()

	require.NoError(t, s.RunPreOpen(ctx, impls))

	records := b.records()
	assert.Equal(t, []string{ledger.KindRunStart}, kindsOf(records), "preflight and backup must be able to precede the stores opening")
	assert.Equal(t, []int{1}, records[0].Pending)
	assert.Empty(t, order)

	require.NoError(t, s.RunPostOpen(ctx, impls))
	assert.Equal(t, []int{1}, order)
	assert.Equal(t, []string{ledger.KindRunStart, ledger.KindStepStart, ledger.KindStepDone, ledger.KindRunEnd}, b.kinds())
}

func TestRun_PostOpenNeedsTheRunPreOpenStarted(t *testing.T) {
	b := newBench(t, newStep(1, "late", step.PostOpen, 0, 0))
	var order []int
	s := b.begin()

	err := s.RunPostOpen(context.Background(), tracing(&order, 1))

	require.ErrorContains(t, err, "RunPreOpen")
	assert.Nil(t, s.Halt())
	assert.Empty(t, order)
	assert.NoDirExists(t, b.home.MigrateDir())
}

func TestRun_CancelledContextStopsBetweenStepsWithoutAHalt(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0), newStep(2, "b", step.PreOpen, 0, 0))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var order []int
	impls := tracing(&order, 1, 2)
	one := impls[1]
	impls[1] = implOf(func(cp *savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		cancel()
		return one.Apply(ctx, step.Env{}, cp)
	})
	s := b.begin()

	err := s.RunPreOpen(ctx, impls)

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, s.Halt(), "an interruption is not a failure")
	assert.Equal(t, []int{1}, order)
	records := b.records()
	assert.Equal(t, []string{ledger.KindRunStart, ledger.KindStepStart, ledger.KindStepDone, ledger.KindRunEnd}, kindsOf(records))
	assert.Equal(t, ledger.OutcomeInterrupted, records[3].Outcome)
	require.NoError(t, s.Close())

	require.NoError(t, b.begin().RunPreOpen(context.Background(), impls))
	assert.Equal(t, []int{1, 2}, order, "the next boot resumes where the run stopped")
}

func TestRun_ContextCancelledBeforeTheFirstStepEndsTheRunInterrupted(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var order []int
	s := b.begin()

	err := s.RunPreOpen(ctx, tracing(&order, 1))

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, s.Halt())
	assert.Empty(t, order)
	records := b.records()
	assert.Equal(t, []string{ledger.KindRunStart, ledger.KindRunEnd}, kindsOf(records))
	assert.Equal(t, ledger.OutcomeInterrupted, records[1].Outcome)
	assert.Equal(t, records[0].Run, records[1].Run)
}

func TestProgress_ReportsThePhaseAndStep(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0), newStep(2, "b", step.PostOpen, 0, 0))
	s := b.begin()
	assert.Equal(t, step.Progress{}, s.Progress())
	entered, release := make(chan struct{}), make(chan struct{})
	impls := healthy(1)
	impls[1] = implOf(func(*savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		close(entered)
		<-release
		return nil, nil
	})
	var inPostOpen step.Progress
	impls[2] = implOf(func(*savepoint.Checkpoints) (
		tally.Counts,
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
	assert.Equal(t, step.Progress{Phase: step.PreOpen, Step: step.ID{Number: 1, Name: "a"}, Index: 1, Total: 2}, s.Progress())
	close(release)
	require.NoError(t, <-done)

	require.NoError(t, s.RunPostOpen(ctx, impls))
	assert.Equal(t, step.Progress{Phase: step.PostOpen, Step: step.ID{Number: 2, Name: "b"}, Index: 2, Total: 2}, inPostOpen)
}

func TestRun_CancelledContextIsInterruptedNotHalted(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 1))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	marked := make(chan struct{})
	interruptible := apply.Routines{1: {Apply: func(
		ctx context.Context,
		_ step.Env,
		cp *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		if err := cp.Mark("a", tally.Counts{"files": 1}); err != nil {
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
	var h *halt.Halt
	assert.NotErrorAs(t, err, &h, "an interruption is not a halt")
	assert.Nil(t, s.Halt())
	records := b.records()
	assert.Equal(t, []string{ledger.KindRunStart, ledger.KindStepStart, ledger.KindCheckpoint, ledger.KindRunEnd}, kindsOf(records))
	assert.Equal(t, ledger.OutcomeInterrupted, records[3].Outcome)
	assert.NoFileExists(t, b.home.LayoutFile(), "an interrupted bump leaves LAYOUT alone")
	require.NoError(t, s.Close())

	var sawA bool
	resumed := apply.Routines{1: implOf(func(cp *savepoint.Checkpoints) (
		tally.Counts,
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
			verify: requireInterrupted,
		},
		{
			name: "an unrelated failure while the context is alive",
			stop: func(
				context.Context,
				context.CancelFunc,
			) error {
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
	stopStep step.Step,
	impls apply.Routines,
) {
	stopStep = newStep(1, "a", step.PreOpen, 0, 0)
	impls = apply.Routines{1: {Apply: func(
		context.Context,
		step.Env,
		*savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		return nil, nil
	}}}
	switch where {
	case "plan":
		stopStep.Plan = func(
			ctx context.Context,
			_ step.Env,
		) (
			change.Plan,
			error,
		) {
			return change.Plan{}, stop(ctx, cancel)
		}
	case "apply":
		impls[1] = apply.Routine{Apply: func(
			ctx context.Context,
			_ step.Env,
			_ *savepoint.Checkpoints,
		) (
			tally.Counts,
			error,
		) {
			return nil, stop(ctx, cancel)
		}}
	case "verify":
		impls[1] = apply.Routine{Apply: impls[1].Apply, Verify: func(
			ctx context.Context,
			_ step.Env,
		) error {
			return stop(ctx, cancel)
		}}
	}
	return stopStep, impls
}

func markUndone(
	t *testing.T,
	cp *savepoint.Checkpoints,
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
		require.NoError(t, cp.Mark(key, tally.Counts{"files": 4}))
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
	assert.Equal(t, ledger.OutcomeInterrupted, last.Outcome)
	assert.Empty(t, ofKind(b.records(), ledger.KindStepFail))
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
	assert.Equal(t, ledger.OutcomeFailed, b.records()[len(b.records())-1].Outcome)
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
	stopStep, impls := stoppingAt(where, stop, cancel)
	b := newBench(t, stopStep)
	s := b.begin()

	verify(t, b, s, s.RunPreOpen(ctx, impls))
}

func TestRun_ARecurringStepRunsAgainWhileItsPlanFindsWork(t *testing.T) {
	ctx := context.Background()
	work := true
	var seen []step.Env
	current := newStep(1, "sweep", step.PreOpen, 0, 0)
	current.Recurs = true
	current.Plan = func(
		_ context.Context,
		env step.Env,
	) (
		change.Plan,
		error,
	) {
		seen = append(seen, env)
		if !work {
			return change.Plan{}, nil
		}
		return change.Plan{Actions: []change.Action{{Kind: change.Convert, Subject: "x", Count: 1}}}, nil
	}
	b := newBench(t, current)
	var runs int
	impls := apply.Routines{1: implOf(func(cp *savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		runs++
		key := fmt.Sprintf("k%d", runs)
		return nil, errors.Join(cp.Mark(key, tally.Counts{"n": 1}), cp.Note("note", tally.Note{Detail: key}))
	})}
	var before []ledger.Record
	for _, finds := range []bool{true, true, false} {
		work = finds
		before = b.records()
		s := b.begin()
		require.NoError(t, s.RunPreOpen(ctx, impls))
		require.NoError(t, s.Close())
	}

	assert.Equal(t, 2, runs)
	assert.Equal(t, before, b.records(), "a boot whose plan is empty starts no run")
	last := seen[len(seen)-1]
	assert.Equal(t, tally.Marks{"k1": {"n": 1}, "k2": {"n": 1}}, last.Earlier)
	assert.Equal(t, map[string]tally.Note{"note": {Detail: "k2"}}, last.Notes, "the latest note under a key is the one read back")
}

func recurringBench(
	t *testing.T,
	plan func() error,
	body func() error,
) (
	*bench,
	*bytes.Buffer,
	apply.Routines,
) {
	t.Helper()
	current := newStep(1, "sweep", step.PreOpen, 0, 0)
	current.Recurs = true
	first := true
	current.Plan = func(
		context.Context,
		step.Env,
	) (
		change.Plan,
		error,
	) {
		if first {
			return change.Plan{Actions: []change.Action{{Kind: change.Convert, Subject: "x", Count: 1}}}, nil
		}
		return change.Plan{Actions: []change.Action{{Kind: change.Convert, Subject: "x", Count: 1}}}, plan()
	}
	b := newBench(t, current)
	var logs bytes.Buffer
	b.log = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn}))
	s := b.begin()
	require.NoError(t, s.RunPreOpen(context.Background(), healthy(1)))
	require.NoError(t, s.Close())
	first = false
	return b, &logs, apply.Routines{1: implOf(func(*savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		return nil, body()
	})}
}

func TestBegin_ARecurringStepWhosePlanFailsIsSkippedWithAWarning(t *testing.T) {
	b, logs, impls := recurringBench(t, func() error { return errors.New("cannot look") }, func() error { return nil })
	before := b.records()

	s := b.begin()

	assert.Nil(t, s.Halt())
	require.NoError(t, s.RunPreOpen(context.Background(), impls))
	assert.Equal(t, before, b.records(), "a skipped step starts no run")
	assert.Contains(t, logs.String(), "level=WARN")
	assert.Contains(t, logs.String(), "cannot look")
}

func TestRun_ARecurringStepThatFailsAgainIsSkippedNotAHalt(t *testing.T) {
	b, logs, impls := recurringBench(t, func() error { return nil }, func() error { return errors.New("legacy file damaged") })

	err := b.begin().RunPreOpen(context.Background(), impls)

	require.NoError(t, err)
	recs := b.records()
	require.Len(t, ofKind(recs, ledger.KindStepFail), 1)
	assert.Contains(t, ofKind(recs, ledger.KindStepFail)[0].Error, "legacy file damaged")
	notes := ofKind(recs, ledger.KindNote)
	require.Len(t, notes, 1)
	assert.Equal(t, skippedNote, notes[0].Key)
	assert.Contains(t, notes[0].Detail, "legacy file damaged")
	assert.Equal(t, ledger.OutcomeCompleted, ofKind(recs, ledger.KindRunEnd)[1].Outcome)
	assert.Contains(t, logs.String(), "level=WARN")
}

func TestRun_ARecurringStepWhoseCheckFailsAgainIsSkippedNotAHalt(t *testing.T) {
	b, logs, impls := recurringBench(t, func() error { return nil }, func() error { return nil })
	impls[1] = apply.Routine{Apply: impls[1].Apply, Verify: func(
		context.Context,
		step.Env,
	) error {
		return errors.New("holds 402 rows")
	}}

	require.NoError(t, b.begin().RunPreOpen(context.Background(), impls))

	recs := b.records()
	require.Len(t, ofKind(recs, ledger.KindStepFail), 1)
	assert.Contains(t, ofKind(recs, ledger.KindNote)[0].Detail, "holds 402 rows")
	assert.Equal(t, ledger.OutcomeCompleted, ofKind(recs, ledger.KindRunEnd)[1].Outcome)
	assert.Contains(t, logs.String(), "level=WARN")
}

func TestRun_ANonRecurringStepIgnoresItsPlanOnceApplied(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	var order []int
	for range 2 {
		s := b.begin()
		require.NoError(t, s.RunPreOpen(ctx, tracing(&order, 1)))
		require.NoError(t, s.Close())
	}

	assert.Equal(t, []int{1}, order, "stubPlan has work, and still the step ran once")
}

func TestBegin_ARunKilledWhileARecurringStepRanAgainIsInterrupted(t *testing.T) {
	for _, kill := range []string{ledger.KindRunStart, ledger.KindBackup, ledger.KindCheckpoint} {
		t.Run("after "+kill, func(t *testing.T) {
			requireKilledRunInterrupted(t, kill)
		})
	}
}

func runTwice(
	t *testing.T,
	b *bench,
	impls apply.Routines,
) {
	t.Helper()
	for range 2 {
		s := b.begin()
		require.NoError(t, s.RunPreOpen(context.Background(), impls))
		require.NoError(t, s.Close())
	}
}

func cutAfter(
	recs []ledger.Record,
	run string,
	kind string,
) int {
	return slices.IndexFunc(recs, func(r ledger.Record) bool {
		return r.Run == run && r.Kind == kind
	}) + 1
}

func requireKilledRunInterrupted(
	t *testing.T,
	kill string,
) {
	t.Helper()
	current := planned(newStep(1, "sweep", step.PreOpen, 0, 0), change.Plan{RewritesState: true, Actions: []change.Action{{Kind: change.Convert, Subject: "x", Count: 1}}})
	current.Recurs = true
	b := newBench(t, current)
	testutil.WriteFile(t, b.home, "state/view.db", "rows")
	mark := apply.Routines{1: implOf(func(cp *savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		return nil, cp.Mark("chat", tally.Counts{"rows": 1})
	})}
	runTwice(t, b, mark)
	recs := b.records()
	second := ofKind(recs, ledger.KindRunStart)[1].Run
	cut := cutAfter(recs, second, kill)
	require.Positive(t, cut)
	require.NoError(t, os.Remove(ledger.Path(b.home)))
	b.seedLedger(recs[:cut]...)

	var order []int
	s := b.begin()
	require.NoError(t, s.RunPreOpen(context.Background(), tracing(&order, 1)))

	after := b.records()
	ends := ofKind(after, ledger.KindRunEnd)
	require.Len(t, ends, 3)
	assert.Equal(t, second, ends[1].Run)
	assert.Equal(t, ledger.OutcomeInterrupted, ends[1].Outcome)
	assert.Equal(t, []int{1}, order, "the next boot runs the step again")
	assert.Len(t, ofKind(after, ledger.KindBackup), 2, "one backup for the first run, one for the attempt that was killed")
}

type flushSeen struct {
	written bool
	done    int
	layout  int
}

func TestRun_AStepIsFlushedBeforeItIsDeclaredDone(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PreOpen, 1, 1))
	written := filepath.Join(b.home.Root(), "projects", "moved")
	var seen []flushSeen
	b.flush = func(root string) error {
		_, err := os.Stat(written)
		assert.Equal(t, b.home.Root(), root)
		seen = append(seen, flushSeen{written: err == nil, done: len(ofKind(b.records(), ledger.KindStepDone)), layout: b.layout()})
		return nil
	}
	impls := healthy(1, 2)
	impls[1] = implOf(func(*savepoint.Checkpoints) (
		tally.Counts,
		error,
	) {
		return nil, os.WriteFile(written, []byte("x"), 0o600)
	})

	require.NoError(t, b.begin().RunPreOpen(context.Background(), impls))

	assert.Equal(t, []flushSeen{{written: true}, {written: true, done: 1, layout: 1}}, seen)
}

func TestRun_AStepThatCannotBeFlushedIsNotDone(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 1))
	broken := errors.New("disk is gone")
	b.flush = func(string) error { return broken }
	var order []int
	first := b.begin()

	err := first.RunPreOpen(ctx, tracing(&order, 1))

	assert.Equal(t, halt.StepFailed, halted(t, err).Reason)
	assert.Empty(t, ofKind(b.records(), ledger.KindStepDone))
	assert.Equal(t, 0, b.layout())
	require.NoError(t, first.Close())
	b.flush = nil
	require.NoError(t, b.begin().RunPreOpen(ctx, tracing(&order, 1)))
	assert.Equal(t, []int{1, 1}, order, "the next boot runs the step again")
}

func TestProgress_CarriesWhatAStepSaysAndNamesTheStretchAfterTheLast(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", step.PostOpen, 0, 0))
	s := b.begin()
	var told step.Progress
	impls := healthy(1)
	impls[1] = apply.Routine{Apply: func(
		_ context.Context,
		env step.Env,
		_ *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		env.Report("copied 3 of 9 rows")
		told = s.Progress()
		return nil, nil
	}}

	require.NoError(t, s.RunPreOpen(ctx, impls))
	require.NoError(t, s.RunPostOpen(ctx, impls))

	assert.Equal(t, "a: copied 3 of 9 rows", told.Step.Name)
	assert.Equal(t, step.Progress{Phase: step.PostOpen, Step: step.ID{Number: 1, Name: "opening your data"}, Index: 1, Total: 1}, s.Progress())
}

func cancellingStatement(
	t *testing.T,
	cancel context.CancelFunc,
) (
	statement string,
) {
	t.Helper()
	name := "cancel_here_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	var once sync.Once
	sqlite.MustRegisterScalarFunction(name, 1, func(
		_ *sqlite.FunctionContext,
		args []driver.Value,
	) (
		driver.Value,
		error,
	) {
		once.Do(cancel)
		return args[0], nil
	})
	statement = "CREATE TABLE copied AS WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT " + name +
		"(i)+1 FROM n) SELECT count(*) FROM n"
	return statement
}

func TestRun_AStatementTheQuitCutsShortIsAnInterruption(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	endless := cancellingStatement(t, cancel)
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "state.db"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, db.Close()) })
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	var statement error
	long := apply.Routines{1: {Apply: func(
		ctx context.Context,
		_ step.Env,
		_ *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		_, statement = db.ExecContext(ctx, endless)
		return nil, statement
	}}}
	s := b.begin()

	err = s.RunPreOpen(ctx, long)

	require.NotErrorIs(t, statement, context.Canceled, "SQLite names no context in what it answers")
	requireInterrupted(t, b, s, err)
	require.ErrorIs(t, err, statement)
	require.NoError(t, s.Close())
	var order []int
	require.NoError(t, b.begin().RunPreOpen(context.Background(), tracing(&order, 1)))
	assert.Equal(t, []int{1}, order, "the next start resumes")
}
