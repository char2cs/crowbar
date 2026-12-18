package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/checkpoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/impl"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/option"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/report"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/run"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func planning(
	p change.Plan,
) func(context.Context, step.Env) (change.Plan, error) {
	return func(
		_ context.Context,
		_ step.Env,
	) (
		change.Plan,
		error,
	) {
		return p, nil
	}
}

func withoutImpl(
	missing int,
) func(int) bool {
	return func(n int) bool {
		return n != missing
	}
}

func bootAfterPreview(
	t *testing.T,
	b *bench,
	impls impl.Impls,
	missing int,
) error {
	t.Helper()
	s := b.begin()
	boot := s.RunPreOpen(context.Background(), impls)
	if missing == 2 {
		require.NoError(t, boot)
		boot = s.RunPostOpen(context.Background(), impls)
	}
	return boot
}

func planStep(
	number int,
	name string,
	phase step.Phase,
	from int,
	to int,
	p change.Plan,
) step.Step {
	s := newStep(number, name, phase, from, to)
	s.Plan = planning(p)
	return s
}

func (b *bench) inspect() (
	report.Report,
	error,
) {
	b.tb.Helper()
	return Inspect(context.Background(), b.home, b.cat, b.implemented, option.Options{FreeBytes: b.free, Explain: b.explain})
}

func TestInspect_IsReadOnly(t *testing.T) {
	steps := []step.Step{
		planStep(1, "a", step.PreOpen, 0, 0, change.Plan{Actions: []change.Action{{Kind: change.Convert, Subject: "state/x", Count: 1}}, RewritesState: true}),
		planStep(2, "b", step.PreOpen, 0, 1, change.Plan{}),
		planStep(3, "c", step.PostOpen, 1, 1, change.Plan{}),
	}

	t.Run("a home with state, a ledger and steps pending", func(t *testing.T) {
		b := newBench(t, steps...)
		testutil.WriteFile(t, b.home, "state/x.db", "database bytes")
		b.seedLedger(
			ledger.Record{Kind: ledger.KindRunStart, At: ledgerEpoch(), Run: "r1", From: intPtr(0), Pending: []int{1, 2, 3}},
			ledger.Record{Kind: ledger.KindRunEnd, At: ledgerEpoch(), Run: "r1", To: intPtr(0), Outcome: ledger.OutcomeInterrupted},
		)
		before := testutil.TreeSnapshot(t, b.home)

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Len(t, got.Steps, 3)
		assert.Equal(t, before, testutil.TreeSnapshot(t, b.home))
		assert.NoFileExists(t, b.home.LayoutFile())
		assert.NoFileExists(t, b.home.LockFile())
		assert.NoDirExists(t, filepath.Join(b.home.MigrateDir(), "backups"))
	})

	t.Run("a dangling run is not closed", func(t *testing.T) {
		b := newBench(t, steps...)
		b.seedLedger(ledger.Record{Kind: ledger.KindRunStart, At: ledgerEpoch(), Run: "r1", From: intPtr(0), Pending: []int{1}})
		before := testutil.TreeSnapshot(t, b.home)

		got, err := b.inspect()

		require.NoError(t, err)
		require.NotNil(t, got.Last)
		assert.True(t, got.Last.End.IsZero())
		assert.Equal(t, before, testutil.TreeSnapshot(t, b.home))
		assert.Equal(t, []string{ledger.KindRunStart}, b.kinds())
	})

	t.Run("a home without state or migrate directories", func(t *testing.T) {
		b := newBench(t, steps...)

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Equal(t, []int{1, 2, 3}, catalog.Numbers(stepsOf(got)))
		assert.Empty(t, testutil.TreeSnapshot(t, b.home))
		assert.NoDirExists(t, b.home.State())
		assert.NoDirExists(t, b.home.MigrateDir())
		assert.False(t, got.LockHeld)
		assert.Nil(t, got.Last)
	})

	t.Run("a home directory that does not exist", func(t *testing.T) {
		b := newBench(t, steps...)
		require.NoError(t, os.Remove(b.home.Root()))

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Len(t, got.Steps, 3)
		assert.NoDirExists(t, b.home.Root())
	})
}

func stepsOf(
	r report.Report,
) (out []step.Step) {
	out = make([]step.Step, 0, len(r.Steps))
	for _, sp := range r.Steps {
		out = append(out, sp.Step)
	}
	return out
}

func TestInspect_ListsWhatASessionWouldRun(t *testing.T) {
	b := newBench(t,
		planStep(1, "a", step.PreOpen, 0, 0, change.Plan{Actions: []change.Action{{Kind: change.Delete, Subject: "x", Count: 2}}}),
		newStep(2, "b", step.PreOpen, 0, 1),
		newStep(3, "c", step.PreOpen, 1, 1),
		newStep(4, "d", step.PostOpen, 1, 1),
	)
	b.seedLedger(
		ledger.Record{Kind: ledger.KindRunStart, At: ledgerEpoch(), Run: "r1", From: intPtr(0), Pending: []int{1, 2, 3, 4}},
		ledger.Record{Kind: ledger.KindStepDone, At: ledgerEpoch(), Run: "r1", Step: 3, Name: "c", Outcome: ledger.OutcomeApplied},
		ledger.Record{Kind: ledger.KindRunEnd, At: ledgerEpoch(), Run: "r1", To: intPtr(0), Outcome: ledger.OutcomeInterrupted},
	)

	got, err := b.inspect()

	require.NoError(t, err)
	assert.Equal(t, b.home.Root(), got.Home)
	assert.Equal(t, 0, got.Layout)
	assert.Equal(t, 1, got.Known)
	assert.Equal(t, []change.Action{{Kind: change.Delete, Subject: "x", Count: 2}}, got.Steps[0].Plan.Actions)
	var order []int
	s := b.begin()
	require.NoError(t, s.RunPreOpen(context.Background(), tracing(&order, 1, 2, 3, 4)))
	require.NoError(t, s.RunPostOpen(context.Background(), tracing(&order, 1, 2, 3, 4)))
	assert.Equal(t, order, catalog.Numbers(stepsOf(got)), "Inspect and a session share one pending computation")
	assert.Equal(t, []int{1, 2, 4}, order, "the applied in-layout step is skipped")
}

func TestInspect_ReportsLockHeld(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	s := b.begin()

	got, err := b.inspect()

	require.NoError(t, err)
	assert.True(t, got.LockHeld)

	require.NoError(t, s.Close())
	got, err = b.inspect()
	require.NoError(t, err)
	assert.False(t, got.LockHeld)
}

func TestInspect_RefusesAHomeBeginRefuses(t *testing.T) {
	steps := []step.Step{newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PostOpen, 1, 1)}
	tests := []struct {
		name   string
		write  func(*bench)
		reason halt.Reason
	}{
		{"a newer layout", func(b *bench) { testutil.WriteFile(b.tb, b.home, "LAYOUT", "9\n") }, halt.LayoutNewer},
		{"an unreadable layout", func(b *bench) { testutil.WriteFile(b.tb, b.home, "LAYOUT", "abc\n") }, halt.LayoutUnreadable},
		{"a corrupt ledger", func(b *bench) {
			testutil.WriteFile(b.tb, b.home, "migrate/ledger.jsonl", "{\"v\":1,\"kind\":\"run.start\"}\ngarbage\n{\"v\":1,\"kind\":\"run.end\"}\n")
		}, halt.LedgerCorrupt},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := newBench(t, steps...)
			tc.write(b)
			before := testutil.TreeSnapshot(t, b.home)

			_, err := b.inspect()

			got := halted(t, err)
			assert.Equal(t, before, testutil.TreeSnapshot(t, b.home))
			assert.Equal(t, tc.reason, got.Reason)
			assert.Equal(t, 1, got.Known)
			want := b.begin().Halt()
			require.NotNil(t, want)
			assert.Equal(t, want, got, "the preview refuses with the halt the boot would")
		})
	}
}

func TestInspect_AStepThisBuildCannotRunIsTheHaltTheBootGives(t *testing.T) {
	tests := []struct {
		name    string
		missing int
		phase   string
	}{
		{name: "a pre-open step", missing: 1, phase: "pre-open"},
		{name: "a post-open step", missing: 2, phase: "post-open"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0), newStep(2, "b", step.PostOpen, 0, 0))
			b.implemented = withoutImpl(tc.missing)
			impls := healthy(3 - tc.missing)
			before := testutil.TreeSnapshot(t, b.home)

			_, err := b.inspect()

			got := halted(t, err)
			assert.Equal(t, before, testutil.TreeSnapshot(t, b.home))
			assert.Equal(t, halt.NoImpl, got.Reason)
			assert.Equal(t, &ident.ID{Number: tc.missing, Name: map[int]string{1: "a", 2: "b"}[tc.missing]}, got.Step)
			assert.Equal(t, tc.phase, got.Phase)
			boot := bootAfterPreview(t, b, impls, tc.missing)
			assert.Equal(t, sessionless(halted(t, boot)), sessionless(got), "the preview halts as the boot does")
		})
	}
}

func TestInspect_AnExplainedPlanFailureIsTheHaltTheBootGives(t *testing.T) {
	damaged := errors.New("file is not a database (26)")
	current := newStep(1, "a", step.PreOpen, 0, 0)
	current.Plan = func(
		_ context.Context,
		_ step.Env,
	) (
		change.Plan,
		error,
	) {
		return change.Plan{}, damaged
	}
	b := newBench(t, current)
	b.explain = func(err error) (
		string,
		bool,
	) {
		return "a database file is damaged", errors.Is(err, damaged)
	}

	_, err := b.inspect()

	got := halted(t, err)
	assert.Equal(t, `migration step 1 "a" could not be planned: a database file is damaged`, got.Message)
	boot := halted(t, b.begin().RunPreOpen(context.Background(), healthy(1)))
	assert.Equal(t, got.Message, boot.Message)
}

func TestInspect_NewerLayoutReturnsHalt(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 1))
	testutil.WriteFile(t, b.home, "LAYOUT", "9\n")

	_, err := b.inspect()

	got := halted(t, err)
	assert.Equal(t, halt.LayoutNewer, got.Reason)
	assert.Equal(t, 9, got.Layout)
	assert.Equal(t, "this home is at layout 9 but this Crowbar only knows layout 1: run a newer Crowbar", got.Message)
}

func TestInspect_ACancelledContextIsNotAHalt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	waiting := newStep(1, "a", step.PreOpen, 0, 0)
	waiting.Plan = func(
		ctx context.Context,
		_ step.Env,
	) (
		change.Plan,
		error,
	) {
		return change.Plan{}, ctx.Err()
	}
	b := newBench(t, waiting)

	_, err := Inspect(ctx, b.home, b.cat, b.implemented, option.Options{})

	require.ErrorIs(t, err, context.Canceled)
	var h *halt.Halt
	assert.NotErrorAs(t, err, &h)
}

func (b *bench) bootBackups(
	impls impl.Impls,
) int {
	b.tb.Helper()
	before := len(ofKind(b.records(), ledger.KindBackup))
	s := b.begin()
	require.NoError(b.tb, s.RunPreOpen(context.Background(), impls))
	require.NoError(b.tb, s.RunPostOpen(context.Background(), impls))
	return len(ofKind(b.records(), ledger.KindBackup)) - before
}

func TestInspect_BackupLine(t *testing.T) {
	rewrites := change.Plan{Actions: []change.Action{{Kind: change.Convert, Subject: "state/x", Count: change.Unknown}}, RewritesState: true}
	neverProbed := func(string) (
		uint64,
		error,
	) {
		return 0, errors.New("free space was probed although no copy is due")
	}

	t.Run("a step that rewrites state asks for a backup the size of state", func(t *testing.T) {
		b := newBench(t, planStep(1, "a", step.PreOpen, 0, 0, rewrites), newStep(2, "b", step.PostOpen, 0, 0))
		testutil.WriteFile(t, b.home, "state/events/a.db", "123")
		testutil.WriteFile(t, b.home, "state/view.db", "4567")
		testutil.WriteFile(t, b.home, "state/.lock", "not counted")
		var probed string
		b.free = func(path string) (
			uint64,
			error,
		) {
			probed = path
			return plentyOfDisk(path)
		}

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Equal(t, report.BackupPlan{Required: true, Bytes: 7, FreeBytes: 1 << 40}, got.Backup)
		assert.Equal(t, b.home.Root(), probed)
		assert.Equal(t, 1, b.bootBackups(healthy(1, 2)))
	})

	t.Run("a plan that leaves state alone needs none and probes nothing", func(t *testing.T) {
		b := newBench(t, planStep(1, "a", step.PreOpen, 0, 0, change.Plan{Actions: []change.Action{{Kind: change.Delete, Subject: "x"}}}))
		testutil.WriteFile(t, b.home, "state/x.db", "bytes")
		b.free = neverProbed

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Equal(t, report.BackupPlan{}, got.Backup)
		assert.Zero(t, b.bootBackups(healthy(1)))
	})

	t.Run("a state with no files has nothing to copy", func(t *testing.T) {
		b := newBench(t, planStep(1, "a", step.PreOpen, 0, 0, rewrites))
		require.NoError(t, os.MkdirAll(filepath.Join(b.home.State(), "empty"), 0o750))
		testutil.WriteFile(t, b.home, "state/.lock", "")
		b.free = neverProbed

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Equal(t, report.BackupPlan{}, got.Backup)
		assert.Zero(t, b.bootBackups(healthy(1)))
	})

	t.Run("files of no bytes are still backed up", func(t *testing.T) {
		b := newBench(t, planStep(1, "a", step.PreOpen, 0, 0, rewrites))
		testutil.WriteFile(t, b.home, "state/upgrades/marker", "")

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Equal(t, report.BackupPlan{Required: true, FreeBytes: 1 << 40}, got.Backup)
		assert.Equal(t, 1, b.bootBackups(healthy(1)), "the boot takes the backup the preview announced")
	})
}

func TestInspect_KeepsTheBackupAnEarlierAttemptTook(t *testing.T) {
	rewrites := change.Plan{Actions: []change.Action{{Kind: change.Convert, Subject: "state/x", Count: change.Unknown}}, RewritesState: true}
	failedBoot := func(t *testing.T) (
		*bench,
		string,
	) {
		t.Helper()
		b := newBench(t, planStep(1, "a", step.PreOpen, 0, 0, rewrites))
		testutil.WriteFile(t, b.home, "state/a.db", "rows")
		s := b.begin()
		boom := impl.Impls{1: implOf(func(*checkpoint.Checkpoints) (
			count.Counts,
			error,
		) {
			return nil, errors.New("boom")
		})}
		assert.Equal(t, halt.StepFailed, halted(t, s.RunPreOpen(context.Background(), boom)).Reason)
		require.NoError(t, s.Close())
		taken := ofKind(b.records(), ledger.KindBackup)
		require.Len(t, taken, 1)
		return b, taken[0].Run
	}

	t.Run("a backup still on disk is kept, so nothing is copied or probed", func(t *testing.T) {
		b, run := failedBoot(t)
		b.free = func(string) (
			uint64,
			error,
		) {
			return 0, errors.New("the retry probes no free space")
		}

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Equal(t, report.BackupPlan{Kept: run}, got.Backup)
		assert.Zero(t, b.bootBackups(healthy(1)), "the retry takes no second copy")
	})

	t.Run("a backup that is gone is taken again", func(t *testing.T) {
		b, _ := failedBoot(t)
		require.NoError(t, os.RemoveAll(filepath.Join(b.home.MigrateDir(), "backups")))

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Equal(t, report.BackupPlan{Required: true, Bytes: 4, FreeBytes: 1 << 40}, got.Backup)
		assert.Equal(t, 1, b.bootBackups(healthy(1)))
	})

	t.Run("a backup a completed run followed is not kept", func(t *testing.T) {
		b, _ := failedBoot(t)
		require.Equal(t, 0, b.bootBackups(healthy(1)), "the retry completes on the kept backup")

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Empty(t, got.Steps)
		assert.Equal(t, report.BackupPlan{}, got.Backup)
	})
}

func TestInspect_ReadsTheLedgerAsBeginLeavesIt(t *testing.T) {
	rewrites := change.Plan{Actions: []change.Action{{Kind: change.Convert, Subject: "state/x", Count: change.Unknown}}, RewritesState: true}
	crashed := func(
		t *testing.T,
		started []int,
	) *bench {
		t.Helper()
		b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0), planStep(2, "b", step.PostOpen, 0, 0, rewrites))
		testutil.WriteFile(t, b.home, "state/a.db", "rows")
		backup := filepath.Join(b.home.MigrateDir(), "backups", "r1", "state")
		testutil.WriteFile(t, b.home, "migrate/backups/r1/state/a.db", "old")
		b.seedLedger(
			ledger.Record{Kind: ledger.KindRunStart, At: minute(0), Run: "r1", From: intPtr(0), Pending: started},
			ledger.Record{Kind: ledger.KindBackup, At: minute(1), Run: "r1", Path: backup, Bytes: 3},
			ledger.Record{Kind: ledger.KindStepDone, At: minute(2), Run: "r1", Step: 1, Name: "a", Outcome: ledger.OutcomeApplied},
		)
		return b
	}

	t.Run("a run with nothing left undone ends completed and its backup retires", func(t *testing.T) {
		b := crashed(t, []int{1})

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Equal(t, report.BackupPlan{Required: true, Bytes: 4, FreeBytes: 1 << 40}, got.Backup)
		require.NotNil(t, got.Last)
		assert.Empty(t, got.Last.Outcome, "the ledger as it is: the run has not ended yet")
		assert.Equal(t, 1, b.bootBackups(healthy(1, 2)))
	})

	t.Run("a run with steps undone ends interrupted and its backup stays in force", func(t *testing.T) {
		b := crashed(t, []int{1, 2})

		got, err := b.inspect()

		require.NoError(t, err)
		assert.Equal(t, report.BackupPlan{Kept: "r1"}, got.Backup)
		assert.Zero(t, b.bootBackups(healthy(1, 2)))
	})
}

func TestInspect_ReportsTheLastRun(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	b.seedLedger(
		ledger.Record{Kind: ledger.KindRunStart, At: minute(0), Run: "r1", Version: "v1", From: intPtr(0), Pending: []int{1}},
		ledger.Record{Kind: ledger.KindStepDone, At: minute(1), Run: "r1", Step: 1, Name: "a", Outcome: ledger.OutcomeApplied, Counts: count.Counts{"n": 3}},
		ledger.Record{Kind: ledger.KindRunEnd, At: minute(2), Run: "r1", To: intPtr(0), Outcome: ledger.OutcomeCompleted},
	)

	got, err := b.inspect()

	require.NoError(t, err)
	require.NotNil(t, got.Last)
	assert.Equal(t, run.Summary{
		ID: "r1", Version: "v1", Outcome: ledger.OutcomeCompleted, Start: minute(0), End: minute(2), Counts: count.Counts{"n": 3},
	}, *got.Last)
	assert.Empty(t, got.Steps, "the step is done")
}
