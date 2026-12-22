package session

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/backup"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/lock"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func TestBegin_NothingPendingWritesNothing(t *testing.T) {
	t.Run("an empty catalog on a fresh home", func(t *testing.T) {
		b := newBench(t)
		s := b.begin()

		require.NoError(t, s.RunPreOpen(context.Background(), nil))
		require.NoError(t, s.RunPostOpen(context.Background(), nil))

		assert.NoFileExists(t, b.home.LayoutFile())
		assert.NoDirExists(t, b.home.MigrateDir())
		assert.Nil(t, s.Halt())
	})

	t.Run("a cancelled context with nothing pending", func(t *testing.T) {
		b := newBench(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		s := b.begin()

		require.NoError(t, s.RunPreOpen(ctx, nil))

		assert.NoDirExists(t, b.home.MigrateDir())
	})

	t.Run("a step that already ran in an earlier session", func(t *testing.T) {
		b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
		var order []int
		first := b.begin()
		require.NoError(t, first.RunPreOpen(context.Background(), tracing(&order, 1)))
		require.NoError(t, first.Close())

		second := b.begin()
		before := testutil.TreeSnapshot(t, b.home)
		require.NoError(t, second.RunPreOpen(context.Background(), tracing(&order, 1)))
		require.NoError(t, second.RunPostOpen(context.Background(), tracing(&order, 1)))

		assert.Equal(t, before, testutil.TreeSnapshot(t, b.home), "the ledger is not appended to")
		assert.Equal(t, []int{1}, order)
	})
}

func TestBegin_ANewHomeStartsAtTheKnownLayoutAndRunsNothing(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PostOpen, 1, 1))
	b.home = testutil.FixtureHome(t)
	var order []int

	s := b.begin()

	require.NoError(t, s.RunPreOpen(context.Background(), tracing(&order, 1, 2)))
	require.NoError(t, s.RunPostOpen(context.Background(), tracing(&order, 1, 2)))
	assert.Empty(t, order)
	assert.Equal(t, step.Progress{}, s.Progress())
	layout, err := os.ReadFile(b.home.LayoutFile())
	require.NoError(t, err)
	assert.Equal(t, "1\n", string(layout))
	assert.NoDirExists(t, b.home.MigrateDir())
}

func TestBegin_ANewHomeThatCannotBeStampedHalts(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 1))
	b.home = testutil.FixtureHome(t)
	require.NoError(t, os.Mkdir(b.home.LayoutFile()+".tmp", 0o700))
	require.NoError(t, os.Mkdir(filepath.Join(b.home.LayoutFile()+".tmp", "held"), 0o700))

	s := b.begin()

	require.NotNil(t, s.Halt())
	assert.Equal(t, halt.IOFailed, s.Halt().Reason)
}

func TestBegin_AHomeThatHoldsDataStillRunsItsSteps(t *testing.T) {
	for _, dir := range []string{"state", "projects", "chats"} {
		t.Run(dir, func(t *testing.T) {
			b := newBench(t, newStep(1, "a", step.PreOpen, 0, 1))
			b.home = testutil.FixtureHome(t)
			require.NoError(t, os.Mkdir(filepath.Join(b.home.Root(), dir), 0o700))
			var order []int

			require.NoError(t, b.begin().RunPreOpen(context.Background(), tracing(&order, 1)))

			assert.Equal(t, []int{1}, order)
		})
	}
}

func TestBegin_AnUpgradedHomeStillRunsItsPendingPostOpenSteps(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PostOpen, 1, 1))
	var order []int
	boot(t, b, tracing(&order, 1, 2))
	s := b.begin()

	require.NoError(t, s.RunPreOpen(context.Background(), tracing(&order, 1, 2)))
	require.NoError(t, s.RunPostOpen(context.Background(), tracing(&order, 1, 2)))

	assert.Equal(t, []int{1, 2}, order)
}

func TestBegin_RefusesAHomeAnotherSessionHolds(t *testing.T) {
	b := newBench(t)
	first := b.begin()

	_, err := Begin(context.Background(), b.home, b.cat, apply.Options{})
	require.ErrorIs(t, err, lock.ErrHomeLocked)

	require.NoError(t, first.Close())
	b.begin()
}

func TestBegin_AHomeItCannotCleanOrRecordIntoHalts(t *testing.T) {
	tests := []struct {
		name  string
		guard func(testing.TB)
		write func(*bench)
		want  string
	}{
		{
			name:  "the backups directory is a file",
			guard: noGuard,
			write: func(b *bench) { testutil.WriteFile(b.tb, b.home, "migrate/backups", "a file, not a directory") },
			want:  "backup: list",
		},
		{
			name:  "a half-written backup that cannot be removed",
			guard: testutil.RequirePermissionEnforcement,
			write: func(b *bench) {
				testutil.WriteFile(b.tb, b.home, "migrate/backups/20261017T010203.000000000Z.partial/state/x", "x")
				readOnly(b.tb, filepath.Join(b.home.MigrateDir(), "backups", "20261017T010203.000000000Z.partial", "state"), 0o500)
			},
			want: "backup: remove",
		},
		{
			name:  "a run left open in a ledger that cannot be written",
			guard: testutil.RequirePermissionEnforcement,
			write: func(b *bench) {
				b.seedLedger(ledger.Record{Kind: ledger.KindRunStart, At: ledgerEpoch(), Run: "r-killed", Pending: []int{1}, From: new(int)})
				readOnly(b.tb, ledger.Path(b.home), 0o400)
			},
			want: "close unfinished run r-killed",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.guard(t)
			b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
			tc.write(b)
			var order []int

			s := b.begin()

			h := s.Halt()
			require.NotNil(t, h)
			assert.Equal(t, halt.IOFailed, h.Reason)
			assert.Contains(t, h.Message, tc.want)
			assert.Same(t, h, halted(t, s.RunPreOpen(context.Background(), tracing(&order, 1))))
			assert.Empty(t, order)
			_, err := lock.Lock(b.home)
			require.ErrorIs(t, err, lock.ErrHomeLocked, "the halted session still holds the home")
		})
	}
}

func noGuard(testing.TB) {}

func readOnly(
	tb testing.TB,
	path string,
	mode os.FileMode,
) {
	tb.Helper()
	require.NoError(tb, os.Chmod(path, mode))
	tb.Cleanup(func() { require.NoError(tb, os.Chmod(path, 0o700)) })
}

func TestBegin_AHomeItCannotLockHaltsHoldingNothing(t *testing.T) {
	tests := []struct {
		name  string
		guard func(testing.TB)
		spoil func(*bench)
		mend  func(*bench)
		want  string
	}{
		{
			name:  "state is a file",
			guard: noGuard,
			spoil: func(b *bench) { testutil.WriteFile(b.tb, b.home, "state", "a file, not a directory") },
			mend:  func(b *bench) { require.NoError(b.tb, os.Remove(b.home.State())) },
			want:  "create state directory",
		},
		{
			name:  "the lock file cannot be opened",
			guard: testutil.RequirePermissionEnforcement,
			spoil: func(b *bench) {
				testutil.WriteFile(b.tb, b.home, "state/.lock", "")
				readOnly(b.tb, b.home.LockFile(), 0)
			},
			mend: func(b *bench) { require.NoError(b.tb, os.Chmod(b.home.LockFile(), 0o600)) },
			want: "open lock file",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.guard(t)
			b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
			tc.spoil(b)
			var order []int

			s := b.begin()

			h := s.Halt()
			require.NotNil(t, h)
			assert.Equal(t, halt.IOFailed, h.Reason)
			assert.Contains(t, h.Message, tc.want)
			assert.Same(t, h, halted(t, s.RunPreOpen(context.Background(), tracing(&order, 1))))
			assert.Empty(t, order)
			assert.NoDirExists(t, b.home.MigrateDir())
			tc.mend(b)
			held, err := lock.Lock(b.home)
			require.NoError(t, err, "the halted session holds no lock")
			require.NoError(t, held.Close())
		})
	}
}

func TestBegin_AHomeThatCannotBeCreatedIsAnError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
	h, err := home.At(filepath.Join(file, "home"))
	require.NoError(t, err)
	cat, err := catalog.New()
	require.NoError(t, err)

	s, err := Begin(context.Background(), h, cat, apply.Options{})

	require.ErrorContains(t, err, "create home")
	require.NotErrorIs(t, err, lock.ErrHomeLocked)
	assert.Nil(t, s)
}

func TestBegin_RefusesANewerLayout(t *testing.T) {
	steps := []step.Step{newStep(1, "a", step.PreOpen, 0, 1), newStep(2, "b", step.PostOpen, 1, 1)}

	t.Run("a fresh newer home gets no migrate directory", func(t *testing.T) {
		b := newBench(t, steps...)
		testutil.WriteFile(t, b.home, "LAYOUT", "5\n")
		testutil.WriteFile(t, b.home, "state/.lock", "")
		before := testutil.TreeSnapshot(t, b.home)
		var order []int

		s := b.begin()

		h := s.Halt()
		require.NotNil(t, h)
		assert.Equal(t, halt.LayoutNewer, h.Reason)
		assert.Contains(t, h.Message, "layout 5")
		assert.Contains(t, h.Message, "layout 1")
		assert.Equal(t, 5, h.Layout)
		assert.Equal(t, 1, h.Known)
		assert.Nil(t, h.Step, "no step is to blame")
		assert.Same(t, h, halted(t, s.RunPreOpen(context.Background(), tracing(&order, 1, 2))))
		assert.Same(t, h, halted(t, s.RunPostOpen(context.Background(), tracing(&order, 1, 2))))
		assert.Empty(t, order)
		assert.NoDirExists(t, b.home.MigrateDir(), "an older binary must not write into a newer home")
		assert.Equal(t, before, testutil.TreeSnapshot(t, b.home))
		raw, err := os.ReadFile(b.home.LayoutFile())
		require.NoError(t, err)
		assert.Equal(t, "5\n", string(raw))
		_, err = lock.Lock(b.home)
		require.ErrorIs(t, err, lock.ErrHomeLocked, "the refused session still holds the home")
	})

	t.Run("a crashed run and half-written backups are left as they are", func(t *testing.T) {
		b := newBench(t, steps...)
		testutil.WriteFile(t, b.home, "LAYOUT", "5\n")
		testutil.WriteFile(t, b.home, "migrate/backups/20261017T010203.000000000Z.partial/state/x", "x")
		testutil.WriteFile(t, b.home, "state/.lock", "")
		b.seedLedger(
			ledger.Record{Kind: ledger.KindRunStart, At: ledgerEpoch(), Run: "r-newer", Pending: []int{1}},
			ledger.Record{Kind: ledger.KindStepStart, At: ledgerEpoch(), Run: "r-newer", Step: 1, Name: "a"},
		)
		before := testutil.TreeSnapshot(t, b.home)

		s := b.begin()

		require.NotNil(t, s.Halt())
		assert.Equal(t, halt.LayoutNewer, s.Halt().Reason)
		assert.Equal(t, ledger.Path(b.home), s.Halt().Ledger)
		assert.Equal(t, before, testutil.TreeSnapshot(t, b.home))
		assert.Equal(t, []string{ledger.KindRunStart, ledger.KindStepStart}, b.kinds(), "the newer binary's run is not ours to close")
	})
}

func TestBegin_UnreadableLayoutHaltsAndNeverRunsAnyStep(t *testing.T) {
	tests := []struct {
		name  string
		write func(*bench)
	}{
		{"empty", func(b *bench) { testutil.WriteFile(b.tb, b.home, "LAYOUT", "") }},
		{"not a number", func(b *bench) { testutil.WriteFile(b.tb, b.home, "LAYOUT", "abc\n") }},
		{"negative", func(b *bench) { testutil.WriteFile(b.tb, b.home, "LAYOUT", "-1\n") }},
		{"a directory", func(b *bench) { require.NoError(b.tb, os.Mkdir(b.home.LayoutFile(), 0o700)) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			b := newBench(t, newStep(1, "legacy", step.PreOpen, 0, 0), newStep(2, "bump", step.PreOpen, 0, 1))
			tc.write(b)
			testutil.WriteFile(t, b.home, "state/.lock", "")
			before := testutil.TreeSnapshot(t, b.home)
			var order []int

			s := b.begin()

			h := s.Halt()
			require.NotNil(t, h)
			assert.Equal(t, halt.LayoutUnreadable, h.Reason)
			assert.Contains(t, h.Message, "LAYOUT")
			assert.Equal(t, 1, h.Known)
			assert.Same(t, h, halted(t, s.RunPreOpen(ctx, tracing(&order, 1, 2))))
			assert.Empty(t, order, "garbage is not a legacy layout")
			assert.NoDirExists(t, b.home.MigrateDir())
			assert.Equal(t, before, testutil.TreeSnapshot(t, b.home))
		})
	}
}

func TestBegin_ALedgerItCannotTrustHalts(t *testing.T) {
	tests := []struct {
		name  string
		write func(*bench)
		want  string
	}{
		{
			name: "garbage in the middle",
			write: func(b *bench) {
				testutil.WriteFile(b.tb, b.home, "migrate/ledger.jsonl",
					`{"v":1,"kind":"run.start","run":"r1"}`+"\n"+"garbage\n"+`{"v":1,"kind":"run.end","run":"r1"}`+"\n")
			},
			want: "line 2",
		},
		{
			name: "a ledger that cannot be read",
			write: func(b *bench) {
				require.NoError(b.tb, os.MkdirAll(ledger.Path(b.home), 0o700))
			},
			want: "is a directory",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
			tc.write(b)
			testutil.WriteFile(t, b.home, "migrate/backups/20261017T010203.000000000Z.partial/state/x", "x")
			testutil.WriteFile(t, b.home, "state/.lock", "")
			before := testutil.TreeSnapshot(t, b.home)
			var order []int

			s := b.begin()

			h := s.Halt()
			require.NotNil(t, h)
			assert.Equal(t, halt.LedgerCorrupt, h.Reason)
			assert.Contains(t, h.Message, tc.want)
			assert.Equal(t, ledger.Path(b.home), h.Ledger)
			assert.Same(t, h, halted(t, s.RunPreOpen(context.Background(), tracing(&order, 1))))
			assert.Empty(t, order)
			assert.Equal(t, before, testutil.TreeSnapshot(t, b.home), "a ledger nobody can read is left for a person")
			_, err := lock.Lock(b.home)
			require.ErrorIs(t, err, lock.ErrHomeLocked)
		})
	}
}

func TestBegin_ClosesADanglingRunAsInterrupted(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	b.seedLedger(
		ledger.Record{Kind: ledger.KindRunStart, At: ledgerEpoch(), Run: "r-killed", Pending: []int{1}, From: new(int)},
		ledger.Record{Kind: ledger.KindStepStart, At: ledgerEpoch(), Run: "r-killed", Step: 1, Name: "a", Phase: "pre-open"},
	)

	s := b.begin()

	records := b.records()
	require.Equal(t, []string{ledger.KindRunStart, ledger.KindStepStart, ledger.KindRunEnd}, kindsOf(records))
	end := records[2]
	assert.Equal(t, "r-killed", end.Run)
	assert.Equal(t, ledger.OutcomeInterrupted, end.Outcome)
	assert.Equal(t, 0, ledger.LayoutOf(end.To))
	assert.NotEmpty(t, end.Error)
	assert.Equal(t, []int{1}, catalog.Numbers(s.pending()), "closing the run does not complete its step")
	assert.Nil(t, s.Halt())

	var order []int
	require.NoError(t, s.RunPreOpen(ctx, tracing(&order, 1)))
	assert.Equal(t, []int{1}, order, "the next run does the work the killed one did not finish")
	assert.Len(t, ofKind(b.records(), ledger.KindRunStart), 2)
}

func TestBegin_ABumpWhoseLayoutLandedBeforeItsDoneRecordIsNotRerun(t *testing.T) {
	ctx := context.Background()
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 1))
	testutil.WriteFile(t, b.home, "LAYOUT", "1\n")
	b.seedLedger(
		ledger.Record{Kind: ledger.KindRunStart, At: ledgerEpoch(), Run: "r-killed", Pending: []int{1}, From: new(int)},
		ledger.Record{Kind: ledger.KindStepStart, At: ledgerEpoch(), Run: "r-killed", Step: 1, Name: "a", Phase: "pre-open"},
	)
	var order []int
	s := b.begin()

	require.NoError(t, s.RunPreOpen(ctx, tracing(&order, 1)))
	require.NoError(t, s.RunPostOpen(ctx, tracing(&order, 1)))

	assert.Empty(t, order, "LAYOUT alone decides a bump is done")
	records := b.records()
	require.Equal(t, []string{ledger.KindRunStart, ledger.KindStepStart, ledger.KindRunEnd}, kindsOf(records), "no new run for nothing to do")
	assert.Equal(t, "r-killed", records[2].Run)
	assert.Equal(t, ledger.OutcomeCompleted, records[2].Outcome, "the bump landed, so the run had nothing left to do")
	assert.Equal(t, 1, ledger.LayoutOf(records[2].To))
}

func TestBegin_ClosesADanglingRunByWhatItLeftUndone(t *testing.T) {
	tests := []struct {
		name    string
		pending []int
		want    string
	}{
		{name: "every step of the run is done", pending: []int{1, 2}, want: ledger.OutcomeCompleted},
		{name: "a step the catalog no longer has", pending: []int{1, 9}, want: ledger.OutcomeInterrupted},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0), newStep(2, "b", step.PreOpen, 0, 0))
			b.seedLedger(append(
				[]ledger.Record{{Kind: ledger.KindRunStart, At: ledgerEpoch(), Run: "r-killed", Pending: tc.pending, From: new(int)}},
				appliedRecords("r-killed", "a", "b")...,
			)...)

			b.begin()

			records := b.records()
			end := records[len(records)-1]
			assert.Equal(t, ledger.KindRunEnd, end.Kind)
			assert.Equal(t, "r-killed", end.Run)
			assert.Equal(t, tc.want, end.Outcome)
		})
	}
}

func rewritingStep(
	n int,
	name string,
) step.Step {
	return planned(newStep(n, name, step.PreOpen, 0, 0), change.Plan{RewritesState: true})
}

func appliedRecords(
	run string,
	names ...string,
) (recs []ledger.Record) {
	for i, name := range names {
		recs = append(recs, ledger.Record{
			Kind: ledger.KindStepDone, At: ledgerEpoch(), Run: run, Step: i + 1, Name: name, Outcome: ledger.OutcomeApplied,
		})
	}
	return recs
}

func TestBegin_AFinishedDanglingRunRetiresItsBackup(t *testing.T) {
	b := newBench(t, rewritingStep(1, "a"), rewritingStep(2, "b"))
	testutil.WriteFile(t, b.home, "state/view.db", "the rows now")
	testutil.WriteFile(t, b.home, "migrate/backups/r-old/state/view.db", "the rows long ago")
	old := filepath.Join(b.home.MigrateDir(), "backups", "r-old")
	b.seedLedger(
		ledger.Record{Kind: ledger.KindRunStart, At: ledgerEpoch(), Run: "r-old", Pending: []int{1}, From: new(int)},
		ledger.Record{Kind: ledger.KindBackup, At: ledgerEpoch(), Run: "r-old", Path: old, Bytes: 17},
		ledger.Record{Kind: ledger.KindStepStart, At: ledgerEpoch(), Run: "r-old", Step: 1, Name: "a", Phase: "pre-open"},
		ledger.Record{Kind: ledger.KindStepDone, At: ledgerEpoch(), Run: "r-old", Step: 1, Name: "a", Phase: "pre-open", Outcome: ledger.OutcomeApplied},
	)
	var order []int
	s := b.begin()

	require.NoError(t, s.RunPreOpen(context.Background(), tracing(&order, 1, 2)))

	assert.Equal(t, []int{2}, order)
	backups := ofKind(b.records(), ledger.KindBackup)
	require.Len(t, backups, 2, "the finished run's backup is not the image a later migration starts from")
	assert.NotEqual(t, old, backups[1].Path)
	assert.Equal(t, "the rows now", backedUpView(t, backups[1].Path))
}

func TestBegin_RemovesHalfWrittenBackups(t *testing.T) {
	b := newBench(t)
	testutil.WriteFile(t, b.home, "migrate/backups/20261017T010203.000000000Z.partial/state/x", "x")
	testutil.WriteFile(t, b.home, "migrate/backups/20261016T010203.000000000Z/state/y", "y")

	b.begin()

	assert.NoDirExists(t, filepath.Join(b.home.MigrateDir(), "backups", "20261017T010203.000000000Z.partial"))
	assert.FileExists(t, filepath.Join(b.home.MigrateDir(), "backups", "20261016T010203.000000000Z", "state", "y"))
}

func TestSession_CloseReleasesTheHomeAndWritesNothing(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	s := b.begin()
	require.NoError(t, s.RunPreOpen(context.Background(), healthy(1)))
	before := testutil.TreeSnapshot(t, b.home)

	require.NoError(t, s.Close())
	require.NoError(t, s.Close(), "closing twice is fine")

	assert.Equal(t, before, testutil.TreeSnapshot(t, b.home))
	held, err := lock.Lock(b.home)
	require.NoError(t, err)
	require.NoError(t, held.Close())
}

func TestSession_CloseWithoutALockIsSafe(t *testing.T) {
	require.NoError(t, (&Session{}).Close())
}

func TestCreateHome_MakesAnOwnerOnlyHome(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	h, err := home.At(filepath.Join(t.TempDir(), "fresh"))
	require.NoError(t, err)

	require.NoError(t, createHome(h))

	info, err := os.Stat(h.Root())
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())
}

func rewriting(
	n int,
	name string,
) step.Step {
	return planned(newStep(n, name, step.PreOpen, 0, 0), change.Plan{RewritesState: true})
}

func boot(
	tb testing.TB,
	b *bench,
	impls apply.Routines,
) {
	tb.Helper()
	s := b.begin()
	require.NoError(tb, s.RunPreOpen(context.Background(), impls))
	require.NoError(tb, s.Close())
}

func TestBegin_KeepsOnlyTheNewestBackupOnceTheMigrationAfterItCompleted(t *testing.T) {
	b := newBench(t, rewriting(1, "a"))
	testutil.WriteFile(t, b.home, "state/view.db", "first image")
	boot(t, b, tracing(new([]int), 1))
	first := ofKind(b.records(), ledger.KindBackup)[0].Path

	later, err := catalog.New(rewriting(1, "a"), rewriting(2, "b"))
	require.NoError(t, err)
	b.cat = later
	testutil.WriteFile(t, b.home, "state/view.db", "second image")
	boot(t, b, tracing(new([]int), 2))
	second := ofKind(b.records(), ledger.KindBackup)[1].Path
	assert.FileExists(t, first, "the boot that took the second backup prunes nothing yet")

	b.begin()

	assert.NoFileExists(t, first)
	assert.Equal(t, "second image", backedUpView(t, second))
	assert.FileExists(t, filepath.Join(b.home.MigrateDir(), "backups", "README.txt"))
}

func TestBegin_KeepsEveryBackupWhileTheLastRunDidNotComplete(t *testing.T) {
	for name, end := range map[string][]ledger.Record{
		"failed":      {{Kind: ledger.KindRunEnd, At: minute(3), Run: "r2", To: intPtr(0), Outcome: ledger.OutcomeFailed}},
		"interrupted": {{Kind: ledger.KindRunEnd, At: minute(3), Run: "r2", To: intPtr(0), Outcome: ledger.OutcomeInterrupted}},
		"dangling":    nil,
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
			testutil.WriteFile(t, b.home, "migrate/backups/20261015T010203.000000000Z", "")
			testutil.WriteFile(t, b.home, "migrate/backups/20261016T010203.000000000Z.tar.gz", "older")
			testutil.WriteFile(t, b.home, "migrate/backups/20261017T010203.000000000Z.tar.gz", "newer")
			b.seedLedger(append([]ledger.Record{
				{Kind: ledger.KindRunStart, At: minute(0), Run: "r1", From: intPtr(0), Pending: []int{1}},
				{Kind: ledger.KindRunEnd, At: minute(1), Run: "r1", To: intPtr(0), Outcome: ledger.OutcomeCompleted},
				{Kind: ledger.KindRunStart, At: minute(2), Run: "r2", From: intPtr(0), Pending: []int{1}},
			}, end...)...)

			b.begin()

			listed, err := backup.List(b.home)
			require.NoError(t, err)
			assert.Equal(t, []string{
				filepath.Join(b.home.MigrateDir(), "backups", "20261016T010203.000000000Z.tar.gz"),
				filepath.Join(b.home.MigrateDir(), "backups", "20261017T010203.000000000Z.tar.gz"),
			}, listed, "a file without the archive suffix is not a backup, and nothing is pruned")
		})
	}
}

func TestBegin_PrunesTheDirectoryBackupsOfEarlierBuildsToo(t *testing.T) {
	b := newBench(t, newStep(1, "a", step.PreOpen, 0, 0))
	testutil.WriteFile(t, b.home, "migrate/backups/20261016T010203.000000000Z/state/view.db", "earlier build")
	testutil.WriteFile(t, b.home, "migrate/backups/20261017T010203.000000000Z.tar.gz", "newest")
	b.seedLedger(
		ledger.Record{Kind: ledger.KindRunStart, At: minute(0), Run: "r1", From: intPtr(0), Pending: []int{1}},
		ledger.Record{Kind: ledger.KindStepDone, At: minute(1), Run: "r1", Step: 1, Name: "a", Outcome: ledger.OutcomeApplied},
		ledger.Record{Kind: ledger.KindRunEnd, At: minute(2), Run: "r1", To: intPtr(0), Outcome: ledger.OutcomeCompleted},
	)

	b.begin()

	assert.NoDirExists(t, filepath.Join(b.home.MigrateDir(), "backups", "20261016T010203.000000000Z"))
	assert.FileExists(t, filepath.Join(b.home.MigrateDir(), "backups", "20261017T010203.000000000Z.tar.gz"))
}
