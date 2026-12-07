package migration

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const (
	StepOwnerOnly = 11

	groupOtherBits fs.FileMode = 0o077
	worktreeDir                = "worktree"
	gitDir                     = ".git"
	projectsDir                = "projects"
)

const narrowSubject = "files and directories others can read → owner-only"

func planOwnerOnly(
	_ context.Context,
	env migrate.Env,
) (
	plan migrate.Plan,
	err error,
) {
	walk, err := ownerOnly(env.Home.Root(), countEntry)
	if err != nil || walk.narrowed == 0 {
		return migrate.Plan{}, err
	}
	return migrate.Plan{Actions: []migrate.Action{{
		Kind: migrate.Convert, Subject: narrowSubject, Count: walk.narrowed,
	}}}, nil
}

func narrowOwnerOnly(
	ctx context.Context,
	env migrate.Env,
	_ *migrate.Checkpoints,
) (
	counts migrate.Counts,
	err error,
) {
	walk, err := ownerOnly(env.Home.Root(), chmodEntry)
	if err != nil {
		return nil, err
	}
	counts = migrate.Counts{"narrowed": walk.narrowed}
	if walk.unreachable > 0 {
		env.Log.WarnContext(ctx, "owner-only: left entries Crowbar may not read or change as they are",
			"count", walk.unreachable, "first", filepath.Join(env.Home.Root(), walk.firstUnreachable))
		counts["unreachable"] = walk.unreachable
	}
	return counts, nil
}

func ownerOnly(
	home string,
	narrow func(w *ownerOnlyWalk, root *os.Root, entry ownerOnlyEntry) (bool, error),
) (
	w ownerOnlyWalk,
	err error,
) {
	root, err := os.OpenRoot(home)
	if err != nil {
		return w, fmt.Errorf("owner-only: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	scan, err := scanHome(root, &w)
	if err != nil {
		return ownerOnlyWalk{}, err
	}
	way := wayToCheckouts(scan.checkouts)
	for _, entry := range scan.open {
		if way[entry.rel] {
			continue
		}
		narrowed, err := narrow(&w, root, entry)
		if err != nil {
			return ownerOnlyWalk{}, err
		}
		if narrowed {
			w.narrowed++
		}
	}
	return w, nil
}

func wayToCheckouts(
	checkouts []string,
) (
	way map[string]bool,
) {
	way = map[string]bool{}
	for _, checkout := range checkouts {
		for dir := filepath.Dir(checkout); !way[dir]; dir = filepath.Dir(dir) {
			way[dir] = true
		}
	}
	return way
}

func countEntry(
	_ *ownerOnlyWalk,
	_ *os.Root,
	_ ownerOnlyEntry,
) (
	narrowed bool,
	err error,
) {
	return true, nil
}

func chmodEntry(
	w *ownerOnlyWalk,
	root *os.Root,
	entry ownerOnlyEntry,
) (
	narrowed bool,
	err error,
) {
	err = root.Chmod(entry.rel, entry.perm&^groupOtherBits)
	if err == nil {
		return true, nil
	}
	if err := w.skip(entry.rel, err); err != nil {
		return false, fmt.Errorf("owner-only: %w", err)
	}
	return false, nil
}

func isCheckout(
	root *os.Root,
	rel string,
	name string,
) (
	checkout bool,
) {
	if name == worktreeDir || name == gitDir {
		return true
	}
	_, err := root.Lstat(filepath.Join(rel, gitDir))
	return err == nil
}
