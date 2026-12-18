package killwrite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/migration"
)

const (
	PointBootMigration = "migrate, boot steps"
	EnvExitAt          = "CROWBAR_TESTHOOKS_EXIT_AT"

	bootCorpusSeed    = 1
	bootCorpusThreads = 40
	bootCommitsBound  = 512
)

var ErrDiverged = errors.New("killwrite: a killed boot migration ended differently from an undisturbed one")

func RunBootMigration(
	ctx context.Context,
	config Config,
	dir string,
) error {
	want, _, err := bootRun(ctx, config, filepath.Join(dir, "undisturbed"), 0)
	if err != nil {
		return fmt.Errorf("kill write %q undisturbed: %w", PointBootMigration, err)
	}
	width := runtime.GOMAXPROCS(0)
	for first := 1; first <= bootCommitsBound; first += width {
		batch := bootBatch(ctx, config, dir, first, min(width, bootCommitsBound-first+1))
		done, err := judgeBatch(batch, want)
		if err != nil || done {
			return err
		}
	}
	return fmt.Errorf("kill write %q: %w", PointBootMigration, ErrUnbounded)
}

type bootOutcome struct {
	commits int
	totals  Totals
	end     bootEnd
	err     error
}

func bootBatch(
	ctx context.Context,
	config Config,
	dir string,
	first int,
	size int,
) []bootOutcome {
	outcomes := make([]bootOutcome, size)
	var group sync.WaitGroup
	for i := range outcomes {
		commits := first + i
		group.Go(func() {
			totals, end, err := bootRun(ctx, config, filepath.Join(dir, strconv.Itoa(commits)), commits)
			outcomes[i] = bootOutcome{commits: commits, totals: totals, end: end, err: err}
		})
	}
	group.Wait()
	return outcomes
}

func judgeBatch(
	batch []bootOutcome,
	want Totals,
) (
	done bool,
	err error,
) {
	for _, outcome := range batch {
		if outcome.err != nil {
			return false, fmt.Errorf("kill write %q at commit %d: %w", PointBootMigration, outcome.commits, outcome.err)
		}
		if outcome.totals != want {
			return false, fmt.Errorf("kill write %q at commit %d: %+v, want %+v: %w", PointBootMigration, outcome.commits, outcome.totals, want, ErrDiverged)
		}
		if outcome.end == bootCompleted {
			return true, nil
		}
	}
	return false, nil
}

func bootRun(
	ctx context.Context,
	config Config,
	dir string,
	commits int,
) (
	totals Totals,
	end bootEnd,
	err error,
) {
	home, err := engine.NewHome(dir)
	if err != nil {
		return Totals{}, bootCompleted, err
	}
	legacy := engine.CrowbarDirIn(home.Root)
	if _, err = migration.GenerateCorpus(ctx, legacy, migration.CorpusSpec{Seed: bootCorpusSeed, Threads: bootCorpusThreads}); err != nil {
		return Totals{}, bootCompleted, fmt.Errorf("legacy home: %w", err)
	}
	spec := specFor(config, home)
	if commits > 0 {
		spec.Env[EnvExitAt] = strconv.Itoa(commits)
	}
	end = bootCompleted
	open, err := openSession(ctx, spec)
	if err != nil {
		if open, end, err = restartAfterBootKill(ctx, config, home, err); err != nil {
			return Totals{}, end, err
		}
	}
	totals, err = (&World{session: open, dir: dir}).totals(ctx)
	return totals, end, errors.Join(err, open.close(ctx), os.RemoveAll(dir))
}

func restartAfterBootKill(
	ctx context.Context,
	config Config,
	home engine.Home,
	bootErr error,
) (
	open *session,
	end bootEnd,
	err error,
) {
	if !diedAtBoot(bootErr) {
		return nil, bootCompleted, bootErr
	}
	if open, err = openSession(ctx, specFor(config, home)); err != nil {
		return nil, bootKilled, fmt.Errorf("restart: %w", err)
	}
	return open, bootKilled, nil
}

func diedAtBoot(
	err error,
) bool {
	var exit *exec.ExitError
	return errors.Is(err, engine.ErrExitedEarly) && errors.As(err, &exit) && diedByHook(exit)
}

func (w *World) totals(
	ctx context.Context,
) (
	totals Totals,
	err error,
) {
	all, err := w.session.snapshot(ctx, "")
	if err != nil {
		return Totals{}, fmt.Errorf("totals: %w", err)
	}
	totals.Spaces = len(all.Spaces)
	for _, space := range all.Spaces {
		snap, err := w.settle(ctx, space)
		if err != nil {
			return Totals{}, fmt.Errorf("totals: space %s: %w", space, err)
		}
		if err = snap.Faults(); err != nil {
			return Totals{}, fmt.Errorf("totals: space %s: %w", space, err)
		}
		totals.Folders += len(snap.Folders)
		totals.Threads += len(snap.Threads)
		totals.Records += len(snap.Records)
	}
	return totals, nil
}
