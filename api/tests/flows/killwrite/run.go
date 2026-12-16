package killwrite

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	maxCommits   = 64
	fireTimeout  = 60 * time.Second
	appliedPoll  = 100 * time.Millisecond
	commitDirFmt = "%d"
)

var (
	ErrUnbounded    = errors.New("killwrite: the write still had commits after the last kill point")
	ErrNotDurable   = errors.New("killwrite: an acknowledged write did not survive the restart")
	ErrNeverApplied = errors.New("killwrite: the write never became visible")
)

func Run(
	ctx context.Context,
	config Config,
	dir string,
	point Point,
) error {
	for commits := 1; commits <= maxCommits; commits++ {
		killed, err := attempt(ctx, config, filepath.Join(dir, strconv.Itoa(commits)), point, commits)
		if err != nil {
			return fmt.Errorf("kill write %q at commit %d: %w", point.Name, commits, err)
		}
		if !killed {
			return nil
		}
	}
	return fmt.Errorf("kill write %q: %w", point.Name, ErrUnbounded)
}

func specFor(
	config Config,
	home engine.Home,
) engine.Spec {
	return engine.Spec{
		Binary:   config.Binary,
		Home:     home,
		Env:      map[string]string{script.EnvScript: config.BranchOutScript},
		Version:  engine.V1,
		Timeouts: engine.DefaultTimeouts(),
		Fakes:    engine.FakesDir(),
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
	home, err := engine.NewHome(dir)
	if err != nil {
		return false, err
	}
	open, err := openSession(ctx, specFor(config, home))
	if err != nil {
		return false, err
	}
	world := &World{session: open, config: config, dir: dir}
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
	if err = point.Seed(ctx, world); err != nil {
		return false, fmt.Errorf("seed: %w", err)
	}
	if err = world.session.arm(ctx, commits); err != nil {
		return false, fmt.Errorf("arm: %w", err)
	}
	fireErr := point.Fire(ctx, world)
	acked := fireErr == nil
	if !acked && world.session.alive(ctx) {
		return false, fmt.Errorf("fire: %w", fireErr)
	}
	if err = awaitApplied(ctx, world, point, acked); err != nil {
		return false, err
	}
	if killed, err = world.session.reap(ctx); err != nil {
		return false, fmt.Errorf("reap: %w", err)
	}
	return killed, verify(ctx, world, point, acked)
}

func awaitApplied(
	ctx context.Context,
	world *World,
	point Point,
	acked bool,
) error {
	if !acked {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, fireTimeout)
	defer cancel()
	ticker := time.NewTicker(appliedPoll)
	defer ticker.Stop()
	for {
		snap, err := world.session.snapshot(ctx, world.Space)
		if err != nil && !world.session.alive(ctx) {
			return nil
		}
		if err == nil && point.Applied(world, snap) && !snap.Open() {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("await: %w: %w", ErrNeverApplied, ctx.Err())
		case <-ticker.C:
		}
	}
}

func verify(
	ctx context.Context,
	world *World,
	point Point,
	acked bool,
) error {
	if err := world.session.restart(ctx); err != nil {
		return fmt.Errorf("restart: %w", err)
	}
	after, err := world.settle(ctx)
	if err != nil {
		return err
	}
	err = errors.Join(after.Faults(), point.Intact(world, after))
	if acked && !point.Applied(world, after) {
		err = errors.Join(err, ErrNotDurable)
	}
	return err
}
