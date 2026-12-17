package migrate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestHalt_FailureHaltsWithTheStepAndKeepsLayout(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0), newStep(2, "b", PreOpen, 0, 1))
	var order []int
	impls := tracing(&order, 1)
	impls[2] = impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		order = append(order, 2)
		return nil, errors.New("boom")
	})
	s := b.begin()

	err := s.RunPreOpen(ctx, impls)

	h := halted(t, err)
	assert.Same(t, h, s.Halt())
	require.EqualError(t, err, h.Message)
	assert.Equal(t, HaltStepFailed, h.Reason)
	require.NotNil(t, h.Step)
	assert.Equal(t, ID{Number: 2, Name: "b"}, *h.Step)
	assert.Equal(t, "pre-open", h.Phase)
	assert.Contains(t, h.Message, "boom")
	assert.Equal(t, 0, h.Layout)
	assert.Equal(t, 1, h.Known)
	assert.Equal(t, filepath.Join(b.home.MigrateDir(), ledgerName), h.Ledger)
	records := b.records()
	assert.Equal(t, []string{
		kindRunStart, kindStepStart, kindStepDone, kindStepStart, kindStepFail, kindRunEnd,
	}, kindsOf(records))
	fail, end := records[4], records[5]
	assert.Equal(t, 2, fail.Step)
	assert.Contains(t, fail.Error, "boom")
	assert.Equal(t, outcomeFailed, end.Outcome)
	assert.Equal(t, h.Run, end.Run)
	assert.NoFileExists(t, b.home.LayoutFile(), "a failed bump leaves LAYOUT alone")
	require.NoError(t, s.Close())

	order = nil
	require.NoError(t, b.begin().RunPreOpen(ctx, tracing(&order, 1, 2)))
	assert.Equal(t, []int{2}, order, "the next boot retries the failed step only")
	assert.Equal(t, 1, b.layout())
}

func TestHalt_AnExplainedCauseIsPlainInTheMessageAndRawInTheLog(t *testing.T) {
	full := errors.New("sqlite: write: database or disk is full (13)")
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0))
	b.explain = func(err error) (
		string,
		bool,
	) {
		return "the disk is full", errors.Is(err, full)
	}
	var logs bytes.Buffer
	b.log = slog.New(slog.NewTextHandler(&logs, nil))
	impls := Impls{1: impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		return nil, fmt.Errorf("step: %w", full)
	})}

	h := halted(t, b.begin().RunPreOpen(context.Background(), impls))

	assert.Contains(t, h.Message, `migration step 1 "a" failed: the disk is full`)
	assert.NotContains(t, h.Message, "(13)")
	assert.Contains(t, ofKind(b.records(), kindStepFail)[0].Error, "(13)")
	assert.Contains(t, logs.String(), `msg="migrate: halted"`)
	assert.Contains(t, logs.String(), `err="step: sqlite: write: database or disk is full (13)"`)
}

func TestHalt_VerifyFailureHalts(t *testing.T) {
	b := newBench(t, newStep(1, "a", PreOpen, 0, 1))
	applied := 0
	bump := impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		applied++
		return nil, nil
	})
	bump.Verify = func(
		context.Context,
		Env,
	) error {
		return errors.New("mismatch")
	}
	s := b.begin()

	err := s.RunPreOpen(context.Background(), Impls{1: bump})

	h := halted(t, err)
	assert.Equal(t, HaltVerifyFailed, h.Reason)
	assert.Contains(t, h.Message, "mismatch")
	assert.Equal(t, 1, applied)
	assert.NoFileExists(t, b.home.LayoutFile(), "Apply alone never bumps the layout")
	assert.Empty(t, ofKind(b.records(), kindStepDone))
	assert.Equal(t, []string{kindRunStart, kindStepStart, kindStepFail, kindRunEnd}, b.kinds())
}

func TestHalt_FailedLayoutWriteHalts(t *testing.T) {
	b := newBench(t, newStep(1, "a", PreOpen, 0, 1))
	bump := healthy(1)[1]
	bump.Verify = func(
		context.Context,
		Env,
	) error {
		return os.Mkdir(b.home.LayoutFile(), 0o700)
	}
	s := b.begin()

	err := s.RunPreOpen(context.Background(), Impls{1: bump})

	h := halted(t, err)
	assert.Equal(t, HaltStepFailed, h.Reason)
	assert.Contains(t, h.Message, "LAYOUT")
	assert.Empty(t, ofKind(b.records(), kindStepDone))
}

func TestHalt_MissingImplHalts(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0), newStep(2, "b", PreOpen, 0, 0))
	var order []int
	s := b.begin()

	err := s.RunPreOpen(ctx, tracing(&order, 1))

	h := halted(t, err)
	assert.Equal(t, HaltNoImpl, h.Reason)
	require.NotNil(t, h.Step)
	assert.Equal(t, 2, h.Step.Number)
	assert.Empty(t, order, "no step runs when any step of the phase cannot")
	assert.Empty(t, h.Ledger, "there is no ledger file to point at yet")
	assert.NoDirExists(t, b.home.MigrateDir())
	require.NoError(t, s.Close())

	nilApply := b.begin()
	err = nilApply.RunPreOpen(ctx, Impls{1: {}, 2: {}})
	assert.Equal(t, HaltNoImpl, halted(t, err).Reason, "an Impl without Apply is no implementation")
}

func TestHalt_MissingImplInPostOpenEndsTheRunWithoutAStepFailure(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0), newStep(2, "b", PostOpen, 0, 0))
	s := b.begin()
	require.NoError(t, s.RunPreOpen(ctx, healthy(1)))

	err := s.RunPostOpen(ctx, healthy(1))

	h := halted(t, err)
	assert.Equal(t, HaltNoImpl, h.Reason)
	require.NotNil(t, h.Step)
	assert.Equal(t, 2, h.Step.Number)
	records := b.records()
	assert.Equal(t, []string{kindRunStart, kindStepStart, kindStepDone, kindRunEnd}, kindsOf(records), "step 2 never started, so it did not fail")
	assert.Equal(t, outcomeFailed, records[3].Outcome)
}

func TestHalt_DoesNotPointAtABackupThatIsGone(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, planned(newStep(1, "a", PreOpen, 0, 0), Plan{RewritesState: true}))
	testutil.WriteFile(t, b.home, "state/view.db", "rows")
	first := b.begin()
	h := halted(t, first.RunPreOpen(ctx, Impls{1: impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		return nil, errors.New("boom")
	})}))
	require.NotEmpty(t, h.Backup)
	require.NoError(t, first.Close())
	require.NoError(t, os.RemoveAll(h.Backup))

	again := halted(t, b.begin().RunPreOpen(ctx, Impls{}))

	assert.Equal(t, HaltNoImpl, again.Reason)
	assert.Empty(t, again.Backup, "a path nobody can restore from is not offered")
}

func TestHalt_EverythingAfterReturnsTheHalt(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0), newStep(2, "b", PostOpen, 0, 0))
	var order []int
	impls := tracing(&order, 1, 2)
	impls[1] = impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		return nil, errors.New("boom")
	})
	s := b.begin()
	first := halted(t, s.RunPreOpen(ctx, impls))

	assert.Same(t, first, halted(t, s.RunPostOpen(ctx, impls)))
	assert.Same(t, first, halted(t, s.RunPreOpen(ctx, impls)))
	assert.Empty(t, order, "no step runs after a halt")
}

func TestHalt_FailureStaysHaltedWhenTheLedgerCannotRecordIt(t *testing.T) {
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0))
	s := b.begin()
	closeLedger := impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		require.NoError(t, s.led.Close())
		return nil, errors.New("boom")
	})

	err := s.RunPreOpen(context.Background(), Impls{1: closeLedger})

	h := halted(t, err)
	assert.Same(t, h, s.Halt())
	assert.Equal(t, HaltStepFailed, h.Reason)
	assert.Contains(t, h.Message, "boom", "the step's own error stays the cause")
	require.ErrorIs(t, err, os.ErrClosed, "the append failure travels with the halt")
}

func TestHalt_AnUnrecordedBumpStillHaltsAndKeepsTheBump(t *testing.T) {
	b := newBench(t, newStep(1, "a", PreOpen, 0, 1))
	s := b.begin()
	closeLedger := impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		return nil, s.led.Close()
	})

	err := s.RunPreOpen(context.Background(), Impls{1: closeLedger})

	h := halted(t, err)
	assert.Equal(t, HaltStepFailed, h.Reason)
	assert.Equal(t, 1, h.Layout, "the bump landed and LAYOUT alone decides it is done")
	assert.Equal(t, 1, b.layout())
	require.ErrorIs(t, err, os.ErrClosed)
}

func TestHalt_LedgerFailuresAroundTheRun(t *testing.T) {
	tests := []struct {
		name string
		arm  func(*bench)
		trip func(*Session) bool
		want string
	}{
		{
			name: "the ledger cannot be opened",
			arm: func(b *bench) {
				require.NoError(b.tb, os.WriteFile(b.home.MigrateDir(), []byte("in the way"), 0o600))
			},
			want: "open ledger",
		},
		{
			name: "run.start cannot be written",
			trip: func(s *Session) bool { return s.led != nil },
			want: "start run",
		},
		{
			name: "step.start cannot be written",
			trip: func(s *Session) bool { return s.run != nil },
			want: "record start",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireLedgerFailureHalts(t, tc.trip, tc.arm, tc.want)
		})
	}
}

func TestHalt_IsSafeToReadWhileTheRunFails(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "late", PostOpen, 0, 0))
	s := b.begin()
	entered, release := make(chan struct{}), make(chan struct{})
	impls := Impls{1: impl(func(*Checkpoints) (
		Counts,
		error,
	) {
		close(entered)
		<-release
		return nil, errors.New("boom")
	})}
	require.NoError(t, s.RunPreOpen(ctx, impls))
	done := make(chan error, 1)
	go func() {
		done <- s.RunPostOpen(ctx, impls)
	}()
	select {
	case <-entered:
	case err := <-done:
		require.FailNow(t, "RunPostOpen returned before step 1 ran", "%v", err)
	}
	seen := make(chan *Halt, 1)
	go func() {
		seen <- s.Halt()
	}()
	close(release)

	h := halted(t, <-done)
	if got := <-seen; got != nil {
		assert.Same(t, h, got)
	}
	assert.Same(t, h, s.Halt())
}

func TestHalt_JSONShape(t *testing.T) {
	keys := func(h Halt) []string {
		raw, err := json.Marshal(h)
		require.NoError(t, err)
		var fields map[string]any
		require.NoError(t, json.Unmarshal(raw, &fields))
		return slices.Sorted(maps.Keys(fields))
	}

	t.Run("every field set", func(t *testing.T) {
		h := Halt{
			Reason: HaltStepFailed, Message: "m", Step: &ID{Number: 2, Name: "b"}, Phase: "pre-open",
			Layout: 1, Known: 3, Run: "r", Ledger: "l", Backup: "b",
		}

		assert.Equal(t, []string{"backup", "known", "layout", "ledger", "message", "phase", "reason", "run", "step"}, keys(h))
		raw, err := json.Marshal(h)
		require.NoError(t, err)
		assert.JSONEq(t, `{
			"reason":"step_failed","message":"m","step":{"number":2,"name":"b"},"phase":"pre-open",
			"layout":1,"known":3,"run":"r","ledger":"l","backup":"b"
		}`, string(raw))
	})

	t.Run("a refusal names no step, run, ledger or backup", func(t *testing.T) {
		h := Halt{Reason: HaltLayoutNewer, Message: "m", Layout: 5, Known: 1}

		assert.Equal(t, []string{"known", "layout", "message", "reason"}, keys(h))
	})
}

func clockClosingLedger(
	t *testing.T,
	s **Session,
	trip func(*Session) bool,
) func() time.Time {
	t.Helper()
	tick := tickingClock()
	return func() time.Time {
		if trip == nil || *s == nil {
			return tick()
		}
		if trip(*s) {
			require.NoError(t, (*s).led.Close())
		}
		return tick()
	}
}

func requireLedgerFailureHalts(
	t *testing.T,
	trip func(*Session) bool,
	arm func(*bench),
	want string,
) {
	t.Helper()
	b := newBench(t, newStep(1, "a", PreOpen, 0, 0), newStep(2, "b", PreOpen, 0, 0))
	var s *Session
	b.clock = clockClosingLedger(t, &s, trip)
	s = b.begin()
	if arm != nil {
		arm(b)
	}
	var order []int

	err := s.RunPreOpen(context.Background(), tracing(&order, 1, 2))

	h := halted(t, err)
	assert.Same(t, h, s.Halt(), "the boot halts, so the health endpoint can say why")
	assert.Equal(t, HaltStepFailed, h.Reason)
	require.NotNil(t, h.Step)
	assert.Equal(t, 1, h.Step.Number, "the step that would have run first")
	assert.Contains(t, h.Message, want)
	assert.Empty(t, order)
}
