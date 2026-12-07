package migration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/paths/worktreepath"
)

const StepCheckoutReach = 13

const reachSubject = "directories on the way to a checkout others cannot traverse → traverse"

func planCheckoutReach(
	_ context.Context,
	env migrate.Env,
) (
	plan migrate.Plan,
	err error,
) {
	dirs, err := unreachableWay(env.Home.Root())
	if err != nil || len(dirs) == 0 {
		return migrate.Plan{}, err
	}
	return migrate.Plan{Actions: []migrate.Action{{
		Kind: migrate.Convert, Subject: reachSubject, Count: int64(len(dirs)),
	}}}, nil
}

func reachCheckouts(
	_ context.Context,
	env migrate.Env,
	_ *migrate.Checkpoints,
) (
	counts migrate.Counts,
	err error,
) {
	home := env.Home.Root()
	dirs, err := unreachableWay(home)
	if err != nil {
		return nil, err
	}
	checkouts, err := homeCheckouts(home)
	if err != nil {
		return nil, err
	}
	for _, checkout := range checkouts {
		if err := worktreepath.Reach(home, filepath.Join(home, checkout)); err != nil {
			return nil, fmt.Errorf("worktree reach: %w", err)
		}
	}
	return migrate.Counts{"reachable": int64(len(dirs))}, nil
}

func unreachableWay(
	home string,
) (
	dirs []string,
	err error,
) {
	checkouts, err := homeCheckouts(home)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	for _, checkout := range checkouts {
		way, err := worktreepath.Unreachable(home, filepath.Join(home, checkout))
		if err != nil {
			return nil, fmt.Errorf("worktree reach: %w", err)
		}
		dirs = append(dirs, unseen(seen, way)...)
	}
	return dirs, nil
}

func homeCheckouts(
	home string,
) (
	checkouts []string,
	err error,
) {
	root, err := os.OpenRoot(home)
	if err != nil {
		return nil, fmt.Errorf("worktree reach: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	scan, err := scanHome(root, &ownerOnlyWalk{})
	return scan.checkouts, err
}

func unseen(
	seen map[string]struct{},
	dirs []string,
) (
	fresh []string,
) {
	for _, dir := range dirs {
		if _, ok := seen[dir]; !ok {
			seen[dir] = struct{}{}
			fresh = append(fresh, dir)
		}
	}
	return fresh
}
