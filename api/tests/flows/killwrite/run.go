package killwrite

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	commitsPerWriteBound = 64
)

var (
	ErrUnbounded    = errors.New("killwrite: the write still had commits after the last kill point")
	ErrNotDurable   = errors.New("killwrite: an acknowledged write did not survive the restart")
	ErrNeverApplied = errors.New("killwrite: the write never became visible")
	ErrMissedKill   = errors.New("killwrite: an armed commit hook missed a commit of the write")
)

func Run(
	ctx context.Context,
	config Config,
	dir string,
	point Point,
) error {
	for commits := 1; commits <= commitsPerWriteBound; commits++ {
		killed, err := attempt(ctx, config, filepath.Join(dir, strconv.Itoa(commits)), point, commits)
		if err != nil {
			return fmt.Errorf("kill write %q at commit %d: %w", point.Name, commits, err)
		}
		if !killed {
			return confirmed(ctx, config, dir, point, commits+1)
		}
	}
	return fmt.Errorf("kill write %q: %w", point.Name, ErrUnbounded)
}

func confirmed(
	ctx context.Context,
	config Config,
	dir string,
	point Point,
	commits int,
) error {
	killed, err := attempt(ctx, config, filepath.Join(dir, strconv.Itoa(commits)), point, commits)
	if err != nil {
		return fmt.Errorf("kill write %q at commit %d: %w", point.Name, commits, err)
	}
	if killed {
		return fmt.Errorf("kill write %q at commit %d: %w", point.Name, commits, ErrMissedKill)
	}
	return nil
}

func specFor(
	config Config,
	home sandbox.Home,
) engine.Spec {
	return engine.Spec{
		Binary:   config.Binary,
		Home:     home,
		Env:      map[string]string{script.EnvScript: config.BranchOutScript},
		Version:  daemon.V1,
		Timeouts: engine.DefaultTimeouts(),
		Fakes:    provider.FakesDir(),
	}
}

func attempt(
	ctx context.Context,
	config Config,
	dir string,
	point Point,
	commits int,
) (
	killed bool,
	err error,
) {
	home, err := sandbox.NewHome(dir)
	if err != nil {
		return false, err
	}
	open, err := openSession(ctx, specFor(config, home))
	if err != nil {
		return false, err
	}
	world := &World{session: open, dir: dir}
	killed, err = strike(ctx, world, point, commits)
	if err != nil {
		return false, errors.Join(err, open.close(ctx))
	}
	return killed, open.close(ctx)
}

func strike(
	ctx context.Context,
	world *World,
	point Point,
	commits int,
) (
	killed bool,
	err error,
) {
	scenario, err := prime(ctx, world, point, commits)
	if err != nil {
		return false, err
	}
	fireErr := point.Fire(ctx, world, scenario)
	if err = await(ctx, world, point, scenario, fireErr); err != nil {
		return false, err
	}
	if killed, err = world.session.reap(ctx); err != nil {
		return false, fmt.Errorf("reap: %w", err)
	}
	return killed, verify(ctx, world, point, scenario, fireErr)
}

func prime(
	ctx context.Context,
	world *World,
	point Point,
	commits int,
) (
	Scenario,
	error,
) {
	scenario, err := point.Seed(ctx, world)
	if err != nil {
		return Scenario{}, fmt.Errorf("seed: %w", err)
	}
	if err = world.session.arm(ctx, commits); err != nil {
		return Scenario{}, fmt.Errorf("arm: %w", err)
	}
	return scenario, nil
}

func await(
	ctx context.Context,
	world *World,
	point Point,
	scenario Scenario,
	fireErr error,
) error {
	if fireErr == nil {
		return awaitApplied(ctx, world, point, scenario)
	}
	if world.session.alive(ctx) {
		return fmt.Errorf("fire: %w", fireErr)
	}
	return nil
}

func awaitApplied(
	ctx context.Context,
	world *World,
	point Point,
	scenario Scenario,
) error {
	applied := false
	err := Until(ctx, func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		snap, err := world.session.snapshot(ctx, scenario.Space)
		if err != nil && !world.session.alive(ctx) {
			return true, nil
		}
		applied = err == nil && point.Applied(scenario, snap) && !snap.Open()
		return applied, nil
	})
	if err != nil {
		return fmt.Errorf("await: %w: %w", ErrNeverApplied, err)
	}
	if !applied {
		return nil
	}
	return world.quiesce(ctx, scenario.Space)
}

func verify(
	ctx context.Context,
	world *World,
	point Point,
	scenario Scenario,
	fireErr error,
) error {
	if err := world.session.restart(ctx); err != nil {
		return fmt.Errorf("restart: %w", err)
	}
	after, err := world.settle(ctx, scenario.Space)
	if err != nil {
		return err
	}
	err = errors.Join(after.Faults(), point.Intact(scenario, after))
	if point.acknowledged(fireErr) && !point.Applied(scenario, after) {
		err = errors.Join(err, ErrNotDurable)
	}
	return err
}
