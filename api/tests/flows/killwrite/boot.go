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
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
	"github.com/char2cs/crowbar/api/tests/migration/corpus"
	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"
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
	if _, err = corpus.Generate(ctx, legacy, plan.Spec{Seed: bootCorpusSeed, Threads: bootCorpusThreads}); err != nil {
		return world.Totals{}, bootCompleted, fmt.Errorf("legacy home: %w", err)
	}
	spec, err := specFor(config, home)
	if err != nil {
		return world.Totals{}, bootCompleted, err
	}
	undisturbed, err := specFor(config, home)
	if err != nil {
		return world.Totals{}, bootCompleted, err
	}
	if commits > 0 {
		spec.Env[EnvExitAt] = strconv.Itoa(commits)
	}
	end = bootCompleted
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		if open, end, err = restartAfterBootKill(ctx, undisturbed, err); err != nil {
			return world.Totals{}, end, err
		}
	}
	totals, killed, err := settledTotals(ctx, &world.World{Session: open, Dir: dir}, undisturbed)
	if killed {
		end = bootKilled
	}
	return totals, end, errors.Join(err, open.Close(ctx), os.RemoveAll(dir))
}

func settledTotals(
	ctx context.Context,
	rig *world.World,
	undisturbed engine.Spec,
) (
	totals world.Totals,
	killed bool,
	err error,
) {
	totals, readErr := rig.Totals(ctx)
	killed, err = rig.Session.Reap(ctx)
	if err != nil || !killed {
		return totals, false, errors.Join(readErr, err)
	}
	if err = rig.Session.RestartWith(ctx, undisturbed); err != nil {
		return world.Totals{}, true, fmt.Errorf("restart: %w", err)
	}
	totals, err = rig.Totals(ctx)
	return totals, true, err
}

func restartAfterBootKill(
	ctx context.Context,
	undisturbed engine.Spec,
	bootErr error,
) (
	open *session.Session,
	end bootEnd,
	err error,
) {
	if !diedAtBoot(bootErr) {
		return nil, bootCompleted, bootErr
	}
	if open, err = session.OpenSession(ctx, undisturbed); err != nil {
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
