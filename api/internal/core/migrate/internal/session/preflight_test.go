package session

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/archive"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/backup"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/checkpoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/disk"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/impl"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

func planned(
	current step.Step,
	p change.Plan,
) step.Step {
	current.Plan = planning(p)
	return current
}

func planFailing(
	err error,
) func(context.Context, step.Env) (change.Plan, error) {
	return func(
		_ context.Context,
		_ step.Env,
	) (
		change.Plan,
		error,
	) {
		return change.Plan{}, err
	}
}

func probeFailing(
	err error,
) disk.FreeBytesFunc {
	return func(string) (
		uint64,
		error,
	) {
		return 0, err
	}
}

func writeState(
	tb testing.TB,
	b *bench,
	content string,
) {
	tb.Helper()
	if content == "" {
		return
	}
	testutil.WriteFile(tb, b.home, "state/view.db", content)
}

func arranged(
	b *bench,
	arrange func(*bench),
) {
	if arrange == nil {
		return
	}
	arrange(b)
}

func stateFiles(
	tb testing.TB,
	b *bench,
) (out []string) {
	tb.Helper()
	for _, line := range testutil.TreeSnapshot(tb, b.home) {
		if strings.HasPrefix(line, "state/") {
			out = append(out, line)
		}
	}
	return out
}

func TestRun_PlanErrorHalts(t *testing.T) {
	failing := newStep(2, "b", step.PostOpen, 0, 0)
	failing.Plan = planFailing(errors.New("cannot count rows"))
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0), failing)
	var order []int
	s := b.begin()

	err := s.RunPreOpen(context.Background(), tracing(&order, 1, 2))

	h := halted(t, err)
	assert.Same(t, h, s.Halt())
	assert.Equal(t, halt.PlanFailed, h.Reason)
	require.NotNil(t, h.Step)
	assert.Equal(t, ident.ID{Number: 2, Name: "b"}, *h.Step, "every pending step is planned, whichever its phase")
	assert.Equal(t, "post-open", h.Phase)
	assert.Contains(t, h.Message, "cannot count rows")
	assert.Empty(t, order, "no step runs when any plan fails")
	records := b.records()
	assert.Equal(t, []string{ledger.KindRunStart, ledger.KindRunEnd}, kindsOf(records), "no step ran, so no step failed")
	assert.Equal(t, ledger.OutcomeFailed, records[1].Outcome)
	assert.Equal(t, h.Run, records[1].Run)
}

func TestRun_BacksUpStateBeforeTheFirstStepWhenAPlanRewritesIt(t *testing.T) {
	ctx := context.Background()
	b := newBench(t,
		newStep(1, "a", step.PreOpen, 0, 0),
		planned(newStep(2, "b", step.PostOpen, 0, 0), change.Plan{RewritesState: true}),
	)
	testutil.WriteFile(t, b.home, "state/view.db", "the rows before")
	var backedUp string
	impls := impl.Impls{
		1: implOf(func(*checkpoint.Checkpoints) (
			count.Counts,
			error,
		) {
			run := b.records()[0].Run
			backedUp = backedUpView(t, filepath.Join(b.home.MigrateDir(), "backups", run+archive.Ext))
			return nil, nil
		}),
		2: implOf(func(*checkpoint.Checkpoints) (
			count.Counts,
			error,
		) {
			return nil, errors.New("boom")
		}),
	}
	s := b.begin()
	require.NoError(t, s.RunPreOpen(ctx, impls))

	err := s.RunPostOpen(ctx, impls)

	assert.Equal(t, "the rows before", backedUp)
	h := halted(t, err)
	records := b.records()
	want := filepath.Join(b.home.MigrateDir(), "backups", records[0].Run+archive.Ext)
	assert.Equal(t, want, h.Backup)
	assert.Contains(t, h.Message, want, "the halt names the backup to restore from")
	assert.Equal(t, []string{
		ledger.KindRunStart, ledger.KindBackup, ledger.KindStepStart, ledger.KindStepDone, ledger.KindStepStart, ledger.KindStepFail, ledger.KindRunEnd,
	}, kindsOf(records))
	backup := records[1]
	assert.Equal(t, want, backup.Path)
	assert.Equal(t, int64(len("the rows before")), backup.Bytes)
	assert.Equal(t, records[0].Run, backup.Run)
	assert.NotContains(t, readBackup(t, want), "state/"+".lock", "the lock file is not state")
	assert.FileExists(t, filepath.Join(b.home.MigrateDir(), "backups", "README.txt"), "the restore is written down beside it")
}

func TestRun_NoBackupWhenNoPlanRewritesStateOrStateIsEmpty(t *testing.T) {
	tests := []struct {
		name  string
		plan  change.Plan
		state string
	}{
		{name: "no plan rewrites state", plan: change.Plan{}, state: "rows"},
		{name: "state is empty", plan: change.Plan{RewritesState: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := newBench(t, planned(newStep(1, "a", step.PreOpen, 0, 0), tc.plan))
			writeState(t, b, tc.state)
			var order []int
			s := b.begin()

			require.NoError(t, s.RunPreOpen(context.Background(), tracing(&order, 1)))

			assert.Equal(t, []int{1}, order)
			assert.Empty(t, ofKind(b.records(), ledger.KindBackup))
			assert.NoDirExists(t, filepath.Join(b.home.MigrateDir(), "backups"))
		})
	}
}

func TestRun_InsufficientDiskHaltsBeforeAnyStep(t *testing.T) {
	b := newBench(t, planned(newStep(1, "a", step.PreOpen, 0, 0), change.Plan{RewritesState: true}))
	testutil.WriteFile(t, b.home, "state/view.db", "the rows before")
	b.free = diskOf(1)
	var order []int
	s := b.begin()
	before := stateFiles(t, b)

	err := s.RunPreOpen(context.Background(), tracing(&order, 1))

	h := halted(t, err)
	assert.Equal(t, halt.Preflight, h.Reason)
	assert.Contains(t, h.Message, "free")
	require.NotNil(t, h.Step)
	assert.Equal(t, 1, h.Step.Number)
	assert.Empty(t, order)
	assert.Equal(t, before, stateFiles(t, b))
	assert.Empty(t, h.Backup)
	assertNoBackupFor(t, b.home, h.Run)
	assert.Equal(t, []string{ledger.KindRunStart, ledger.KindRunEnd}, b.kinds())
}

func TestRun_StateThatCannotBeBackedUpHaltsBeforeAnyStep(t *testing.T) {
	b := newBench(t, planned(newStep(1, "a", step.PreOpen, 0, 0), change.Plan{RewritesState: true}))
	testutil.WriteFile(t, b.home, "state/view.db", "rows")
	symlinkOrSkip(t, filepath.Join(b.home.State(), "view.db"), filepath.Join(b.home.State(), "alias"))
	var order []int
	s := b.begin()

	err := s.RunPreOpen(context.Background(), tracing(&order, 1))

	h := halted(t, err)
	assert.Equal(t, halt.Preflight, h.Reason)
	assert.Contains(t, h.Message, "symlink")
	assert.Empty(t, order)
	assertNoBackupFor(t, b.home, h.Run)
}

func TestRun_OneBackupPerMigrationAttempt(t *testing.T) {
	ctx := context.Background()
	rewrites := planned(newStep(1, "a", step.PreOpen, 0, 0), change.Plan{RewritesState: true})
	b := newBench(t, rewrites)
	testutil.WriteFile(t, b.home, "state/view.db", "the rows before")
	attempts := 0
	flaky := impl.Impls{1: implOf(func(*checkpoint.Checkpoints) (
		count.Counts,
		error,
	) {
		attempts++
		testutil.WriteFile(t, b.home, "state/view.db", "half migrated")
		if attempts < 3 {
			return nil, errors.New("boom")
		}
		return nil, nil
	})}
	first := b.begin()
	firstHalt := halted(t, first.RunPreOpen(ctx, flaky))
	require.NotEmpty(t, firstHalt.Backup)
	require.NoError(t, first.Close())

	second := b.begin()
	secondHalt := halted(t, second.RunPreOpen(ctx, flaky))

	assert.Equal(t, firstHalt.Backup, secondHalt.Backup, "the retry's halt points at the pre-migration image")
	assert.NotEqual(t, firstHalt.Run, secondHalt.Run)
	assert.Len(t, ofKind(b.records(), ledger.KindBackup), 1, "a retry takes no second backup")
	assert.Equal(t, "the rows before", backedUpView(t, firstHalt.Backup),
		"partially migrated state never overwrites the image")
	entries, err := backup.List(b.home)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
	require.NoError(t, second.Close())

	third := b.begin()
	require.NoError(t, third.RunPreOpen(ctx, flaky))
	require.NoError(t, third.Close())
	assert.Len(t, ofKind(b.records(), ledger.KindBackup), 1)

	later, err := catalog.New(rewrites, planned(newStep(2, "b", step.PreOpen, 0, 0), change.Plan{RewritesState: true}))
	require.NoError(t, err)
	b.cat = later
	require.NoError(t, b.begin().RunPreOpen(ctx, impl.Impls{2: flaky[1]}))
	backups := ofKind(b.records(), ledger.KindBackup)
	require.Len(t, backups, 2)
	assert.NotEqual(t, backups[0].Path, backups[1].Path)
	assert.Equal(t, "half migrated", backedUpView(t, backups[1].Path))
}

func TestRun_ABackupSomeoneRemovedIsTakenAgain(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, planned(newStep(1, "a", step.PreOpen, 0, 0), change.Plan{RewritesState: true}))
	var logs bytes.Buffer
	b.log = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn}))
	testutil.WriteFile(t, b.home, "state/view.db", "rows")
	failing := impl.Impls{1: implOf(func(*checkpoint.Checkpoints) (
		count.Counts,
		error,
	) {
		return nil, errors.New("boom")
	})}
	first := b.begin()
	firstHalt := halted(t, first.RunPreOpen(ctx, failing))
	require.NoError(t, first.Close())
	require.NoError(t, os.RemoveAll(firstHalt.Backup))

	secondHalt := halted(t, b.begin().RunPreOpen(ctx, failing))

	assert.NotEqual(t, firstHalt.Backup, secondHalt.Backup, "a backup that is gone is no backup")
	assert.FileExists(t, secondHalt.Backup)
	assert.Contains(t, logs.String(), firstHalt.Backup, "the loss of the first image is not silent")
}

func TestRun_ABackupTheLedgerCannotRecordHaltsAndIsNotInForce(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, planned(newStep(1, "a", step.PreOpen, 0, 0), change.Plan{RewritesState: true}))
	testutil.WriteFile(t, b.home, "state/view.db", "rows")
	var s *Session
	tick := tickingClock()
	b.clock = func() time.Time {
		if s != nil && s.run != nil {
			require.NoError(t, s.led.Close())
		}
		return tick()
	}
	s = b.begin()
	var order []int

	err := s.RunPreOpen(ctx, tracing(&order, 1))

	h := halted(t, err)
	assert.Equal(t, halt.Preflight, h.Reason)
	copied := filepath.Join(b.home.MigrateDir(), "backups", h.Run+archive.Ext)
	assert.NoFileExists(t, copied, "a copy the ledger never knew of would never be offered or reused")
	assert.Empty(t, h.Backup, "no durable ledger.Record, so nothing is in force")
	assert.Empty(t, order)
	require.NoError(t, s.Close())

	b.clock = tick
	require.NoError(t, b.begin().RunPreOpen(ctx, tracing(&order, 1)))
	backups := ofKind(b.records(), ledger.KindBackup)
	require.Len(t, backups, 1)
	assert.NotEqual(t, copied, backups[0].Path, "the next boot backs up afresh")
	assert.Equal(t, []int{1}, order)
}

func sessionless(
	h *halt.Halt,
) halt.Halt {
	c := *h
	c.Run, c.Ledger = "", ""
	return c
}

func TestInspect_APreflightFailureIsTheHaltTheBootGives(t *testing.T) {
	rewrites := change.Plan{Actions: []change.Action{{Kind: change.Convert, Subject: "state/x", Count: change.Unknown}}, RewritesState: true}
	tests := []struct {
		name      string
		plan      func(context.Context, step.Env) (change.Plan, error)
		arrange   func(*bench)
		reason    halt.Reason
		message   string
		hasBackup bool
	}{
		{
			name:   "a step whose plan fails",
			plan:   planFailing(errors.New("view.db is locked")),
			reason: halt.PlanFailed, message: "view.db is locked",
		},
		{
			name: "a symlink in state",
			plan: planning(rewrites),
			arrange: func(b *bench) {
				testutil.WriteFile(b.tb, b.home, "state/a.db", "rows")
				symlinkOrSkip(b.tb, filepath.Join(b.home.State(), "a.db"), filepath.Join(b.home.State(), "alias.db"))
			},
			reason: halt.Preflight, message: "unsupported symlink",
		},
		{
			name: "no room for the copy",
			plan: planning(rewrites),
			arrange: func(b *bench) {
				testutil.WriteFile(b.tb, b.home, "state/a.db", "rows")
				b.free = diskOf(1)
			},
			reason: halt.Preflight, message: "not enough free disk space",
		},
		{
			name: "free space that cannot be probed",
			plan: planning(rewrites),
			arrange: func(b *bench) {
				testutil.WriteFile(b.tb, b.home, "state/a.db", "rows")
				b.free = probeFailing(errors.New("statfs: no such device"))
			},
			reason: halt.Preflight, message: "statfs: no such device",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := newStep(2, "b", step.PostOpen, 0, 0)
			current.Plan = tc.plan
			b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0), current)
			arranged(b, tc.arrange)
			before := testutil.TreeSnapshot(t, b.home)

			_, err := b.inspect()

			got := halted(t, err)
			assert.Equal(t, before, testutil.TreeSnapshot(t, b.home))
			assert.Equal(t, tc.reason, got.Reason)
			assert.Contains(t, got.Message, tc.message)
			assert.Equal(t, &ident.ID{Number: 2, Name: "b"}, got.Step)
			assert.Equal(t, "post-open", got.Phase)
			assert.Equal(t, tc.hasBackup, got.Backup != "", "a retry's halt names the backup it keeps")
			boot := b.begin().RunPreOpen(context.Background(), healthy(1, 2))
			assert.Equal(t, sessionless(halted(t, boot)), sessionless(got), "the preview halts as the boot does")
		})
	}
}
