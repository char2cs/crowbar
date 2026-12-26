package session

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/disk"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func tickingClock() func() time.Time {
	at := ledgerEpoch()
	return func() time.Time {
		at = at.Add(time.Second)
		return at
	}
}

type bench struct {
	tb          testing.TB
	home        home.Home
	cat         *catalog.Catalog
	clock       func() time.Time
	log         *slog.Logger
	free        disk.FreeBytesFunc
	implemented func(number int) bool
	explain     func(error) (string, bool)
	flush       func(root string) error
}

func newBench(
	tb testing.TB,
	steps ...step.Step,
) *bench {
	tb.Helper()
	cat, err := catalog.New(steps...)
	require.NoError(tb, err)
	h := testutil.FixtureHome(tb)
	require.NoError(tb, os.Mkdir(filepath.Join(h.Root(), "projects"), 0o700))
	return &bench{
		tb: tb, home: h, cat: cat, clock: tickingClock(),
		free: plentyOfDisk, implemented: func(int) bool { return true },
	}
}

func (b *bench) begin() *Session {
	b.tb.Helper()
	s, err := Begin(context.Background(), b.home, b.cat, apply.Options{
		Version: "v-test", Clock: b.clock, Log: b.log, FreeBytes: b.free, Explain: b.explain, Flush: b.flush,
	})
	require.NoError(b.tb, err)
	b.tb.Cleanup(func() {
		require.NoError(b.tb, s.Close())
	})
	return s
}

func (b *bench) records() []ledger.Record {
	b.tb.Helper()
	records, err := ledger.Read(ledger.Path(b.home))
	require.NoError(b.tb, err)
	return records
}

func (b *bench) seedLedger(
	recs ...ledger.Record,
) {
	b.tb.Helper()
	l, err := ledger.Open(ledger.Path(b.home))
	require.NoError(b.tb, err)
	for _, r := range recs {
		require.NoError(b.tb, l.Append(r))
	}
	require.NoError(b.tb, l.Close())
}

func (b *bench) kinds() []string {
	b.tb.Helper()
	return kindsOf(b.records())
}

func (b *bench) layout() int {
	b.tb.Helper()
	layout, err := durable.ReadLayout(b.home)
	require.NoError(b.tb, err)
	return layout
}

func kindsOf(
	recs []ledger.Record,
) (out []string) {
	out = make([]string, 0, len(recs))
	for _, r := range recs {
		out = append(out, r.Kind)
	}
	return out
}

func ofKind(
	recs []ledger.Record,
	kind string,
) (out []ledger.Record) {
	for _, r := range recs {
		if r.Kind == kind {
			out = append(out, r)
		}
	}
	return out
}

func implOf(
	fn func(cp *savepoint.Checkpoints) (tally.Counts, error),
) apply.Routine {
	return apply.Routine{Apply: func(
		_ context.Context,
		_ step.Env,
		cp *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		return fn(cp)
	}}
}

func healthy(
	numbers ...int,
) (impls apply.Routines) {
	impls = apply.Routines{}
	for _, n := range numbers {
		impls[n] = implOf(func(*savepoint.Checkpoints) (
			tally.Counts,
			error,
		) {
			return nil, nil
		})
	}
	return impls
}

func tracing(
	order *[]int,
	numbers ...int,
) (impls apply.Routines) {
	impls = apply.Routines{}
	for _, n := range numbers {
		impls[n] = implOf(func(*savepoint.Checkpoints) (
			tally.Counts,
			error,
		) {
			*order = append(*order, n)
			return nil, nil
		})
	}
	return impls
}

func halted(
	tb testing.TB,
	err error,
) (h *halt.Halt) {
	tb.Helper()
	require.ErrorAs(tb, err, &h)
	return h
}

func ledgerEpoch() time.Time {
	return time.Date(2026, time.October, 17, 9, 0, 0, 0, time.UTC)
}

func minute(
	n int,
) time.Time {
	return ledgerEpoch().Add(time.Duration(n) * time.Minute)
}

func intPtr(
	v int,
) *int {
	return &v
}

func plentyOfDisk(
	_ string,
) (
	uint64,
	error,
) {
	return 1 << 40, nil
}

func newStep(
	number int,
	name string,
	phase step.Phase,
	from int,
	to int,
) step.Step {
	return step.Step{Number: number, Name: name, Phase: phase, From: from, To: to, Plan: stubPlan}
}

func stubPlan(
	context.Context,
	step.Env,
) (
	change.Plan,
	error,
) {
	return change.Plan{}, nil
}

func readBackup(
	tb testing.TB,
	path string,
) map[string]treeEntry {
	tb.Helper()
	in, err := os.Open(path)
	require.NoError(tb, err)
	defer func() { require.NoError(tb, in.Close()) }()
	zr, err := gzip.NewReader(in)
	require.NoError(tb, err)
	out := map[string]treeEntry{}
	tr := tar.NewReader(zr)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		require.NoError(tb, err)
		if header.Typeflag == tar.TypeDir {
			out[strings.TrimSuffix(header.Name, "/")] = treeEntry{Dir: true}
			continue
		}
		raw, err := io.ReadAll(tr)
		require.NoError(tb, err)
		out[header.Name] = treeEntry{Content: string(raw), Mode: fs.FileMode(header.Mode)}
	}
}

func backedUpView(
	tb testing.TB,
	path string,
) string {
	tb.Helper()
	entry, ok := readBackup(tb, path)["state/view.db"]
	require.True(tb, ok, "the backup holds state/view.db")
	return entry.Content
}

func assertNoBackupFor(
	tb testing.TB,
	h home.Home,
	runID string,
) {
	tb.Helper()
	backups := filepath.Join(h.MigrateDir(), "backups")
	assert.NoFileExists(tb, filepath.Join(backups, runID+".tar.gz.partial"))
	assert.NoFileExists(tb, filepath.Join(backups, runID+".tar.gz"))
}

func symlinkOrSkip(
	tb testing.TB,
	target string,
	link string,
) {
	tb.Helper()
	err := os.Symlink(target, link)
	if err != nil && runtime.GOOS == "windows" {
		tb.Skipf("creating a symlink on Windows needs privileges the runner may lack: %v", err)
	}
	require.NoError(tb, err)
}

func diskOf(
	free uint64,
) disk.FreeBytesFunc {
	return func(string) (
		uint64,
		error,
	) {
		return free, nil
	}
}

type treeEntry struct {
	Dir     bool
	Content string
	Mode    fs.FileMode
}
