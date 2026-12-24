package killwrite

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fake"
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
	config world.Config,
	dir string,
	point world.Point,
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
	config world.Config,
	dir string,
	point world.Point,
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
	config world.Config,
	home sandbox.Home,
) (
	spec engine.Spec,
	err error,
) {
	isolated, err := sandbox.IsolateProvider(home.Root, config.BranchOutScript)
	if err != nil {
		return engine.Spec{}, fmt.Errorf("spec: %w", err)
	}
	return engine.Spec{
		Binary:   config.Binary,
		Home:     home,
		Env:      map[string]string{fake.EnvScript: isolated.Script, sandbox.EnvClaudeConfig: isolated.ClaudeConfig},
		Version:  daemon.V1,
		Timeouts: engine.DefaultTimeouts(),
		Fakes:    provider.FakesDir(),
	}, nil
}

func attempt(
	ctx context.Context,
	config world.Config,
	dir string,
	point world.Point,
	commits int,
) (
	killed bool,
	err error,
) {
	home, err := sandbox.NewHome(ctx, dir, config.Binary.Path)
	if err != nil {
		return false, err
	}
	spec, err := specFor(config, home)
	if err != nil {
		return false, err
	}
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		return false, err
	}
	rig := &world.World{Session: open, Dir: dir}
	killed, err = strike(ctx, rig, point, commits)
	if err != nil {
		return false, errors.Join(err, open.Close(ctx))
	}
	return killed, open.Close(ctx)
}

func strike(
	ctx context.Context,
	rig *world.World,
	point world.Point,
	commits int,
) (
	killed bool,
	err error,
) {
	scenario, err := prime(ctx, rig, point, commits)
	if err != nil {
		return false, err
	}
	fireErr := point.Fire(ctx, rig, scenario)
	if err = await(ctx, rig, point, scenario, fireErr); err != nil {
		return false, err
	}
	if killed, err = rig.Session.Reap(ctx); err != nil {
		return false, fmt.Errorf("reap: %w", err)
	}
	after, err := settledAfterRestart(ctx, rig, point, scenario, fireErr)
	if err != nil {
		return killed, err
	}
	if !killed && !point.Applied(scenario, after) {
		return killed, fmt.Errorf("undisturbed: %w", ErrNeverApplied)
	}
	return killed, nil
}

func prime(
	ctx context.Context,
	rig *world.World,
	point world.Point,
	commits int,
) (
	world.Scenario,
	error,
) {
	scenario, err := point.Seed(ctx, rig)
	if err != nil {
		return world.Scenario{}, fmt.Errorf("seed: %w", err)
	}
	if err = rig.Session.Arm(ctx, commits); err != nil {
		return world.Scenario{}, fmt.Errorf("arm: %w", err)
	}
	return scenario, nil
}

func await(
	ctx context.Context,
	rig *world.World,
	point world.Point,
	scenario world.Scenario,
	fireErr error,
) error {
	if fireErr == nil {
		return awaitApplied(ctx, rig, point, scenario)
	}
	if rig.Session.Alive(ctx) {
		return fmt.Errorf("fire: %w", fireErr)
	}
	return nil
}

func awaitApplied(
	ctx context.Context,
	rig *world.World,
	point world.Point,
	scenario world.Scenario,
) error {
	applied := false
	err := session.Until(ctx, func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		snap, err := rig.Session.Snapshot(ctx, scenario.Space)
		if err != nil && !rig.Session.Alive(ctx) {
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
	return rig.Quiesce(ctx, scenario.Space)
}

func settledAfterRestart(
	ctx context.Context,
	rig *world.World,
	point world.Point,
	scenario world.Scenario,
	fireErr error,
) (
	after snapshot.Snapshot,
	err error,
) {
	if err = rig.Session.Restart(ctx); err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("restart: %w", err)
	}
	if after, err = rig.Settle(ctx, scenario.Space); err != nil {
		return snapshot.Snapshot{}, err
	}
	err = errors.Join(after.Faults(), point.Intact(scenario, after))
	if point.Acknowledged(fireErr) && !point.Applied(scenario, after) {
		err = errors.Join(err, ErrNotDurable)
	}
	return after, err
}
