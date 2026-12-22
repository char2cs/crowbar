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

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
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
	config world.Config,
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

func bootBatch(
	ctx context.Context,
	config world.Config,
	dir string,
	first int,
	size int,
) (
	outcomes []bootOutcome,
) {
	outcomes = make([]bootOutcome, size)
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
	want world.Totals,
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
	config world.Config,
	dir string,
	commits int,
) (
	totals world.Totals,
	end bootEnd,
	err error,
) {
	home, err := sandbox.NewHome(ctx, dir, config.Binary.Path)
	if err != nil {
		return world.Totals{}, bootCompleted, err
	}
	legacy := home.Crowbar
	if _, err = migration.GenerateCorpus(ctx, legacy, plan.Spec{Seed: bootCorpusSeed, Threads: bootCorpusThreads}); err != nil {
		return world.Totals{}, bootCompleted, fmt.Errorf("legacy home: %w", err)
	}
	spec := specFor(config, home)
	if commits > 0 {
		spec.Env[EnvExitAt] = strconv.Itoa(commits)
	}
	end = bootCompleted
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		if open, end, err = restartAfterBootKill(ctx, config, home, err); err != nil {
			return world.Totals{}, end, err
		}
	}
	totals, err = (&world.World{Session: open, Dir: dir}).Totals(ctx)
	return totals, end, errors.Join(err, open.Close(ctx), os.RemoveAll(dir))
}

func restartAfterBootKill(
	ctx context.Context,
	config world.Config,
	home sandbox.Home,
	bootErr error,
) (
	open *session.Session,
	end bootEnd,
	err error,
) {
	if !diedAtBoot(bootErr) {
		return nil, bootCompleted, bootErr
	}
	if open, err = session.OpenSession(ctx, specFor(config, home)); err != nil {
		return nil, bootKilled, fmt.Errorf("restart: %w", err)
	}
	return open, bootKilled, nil
}

func diedAtBoot(
	err error,
) bool {
	var exit *exec.ExitError
	return errors.Is(err, engine.ErrExitedEarly) && errors.As(err, &exit) && session.DiedByHook(exit)
}
