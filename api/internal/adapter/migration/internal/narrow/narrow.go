package narrow

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const (
	groupOtherBits fs.FileMode = 0o077
	worktreeDir                = "worktree"
	gitDir                     = ".git"
	ProjectsDir                = "projects"
)

const narrowSubject = "files and directories others can read → owner-only"

func Plan(
	_ context.Context,
	env migratestep.Env,
) (
	plan change.Plan,
	err error,
) {
	walk, err := ownerOnly(env.Home.Root(), countEntry)
	if err != nil || walk.narrowed == 0 {
		return change.Plan{}, err
	}
	return change.Plan{Actions: []change.Action{{
		Kind: change.Convert, Subject: narrowSubject, Count: walk.narrowed,
	}}}, nil
}

func Apply(
	ctx context.Context,
	env migratestep.Env,
	_ *savepoint.Checkpoints,
) (
	counts tally.Counts,
	err error,
) {
	walk, err := ownerOnly(env.Home.Root(), chmodEntry)
	if err != nil {
		return nil, err
	}
	counts = tally.Counts{"narrowed": walk.narrowed}
	if walk.unreachable > 0 {
		env.Log.WarnContext(ctx, "owner-only: left entries Crowbar may not read or change as they are",
			"count", walk.unreachable, "first", filepath.Join(env.Home.Root(), walk.firstUnreachable))
		counts["unreachable"] = walk.unreachable
	}
	return counts, nil
}

func ownerOnly(
	home string,
	narrow func(w *HomeWalk, root *os.Root, entry walkEntry) (bool, error),
) (
	w HomeWalk,
	err error,
) {
	root, err := os.OpenRoot(home)
	if err != nil {
		return w, fmt.Errorf("owner-only: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	scan, err := ScanHome(root, &w)
	if err != nil {
		return HomeWalk{}, err
	}
	way := wayToCheckouts(scan.Checkouts)
	for _, entry := range scan.Open {
		if way[entry.Rel] {
			continue
		}
		narrowed, err := narrow(&w, root, entry)
		if err != nil {
			return HomeWalk{}, err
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
	_ *HomeWalk,
	_ *os.Root,
	_ walkEntry,
) (
	narrowed bool,
	err error,
) {
	return true, nil
}

func chmodEntry(
	w *HomeWalk,
	root *os.Root,
	entry walkEntry,
) (
	narrowed bool,
	err error,
) {
	err = root.Chmod(entry.Rel, entry.perm&^groupOtherBits)
	if err == nil {
		return true, nil
	}
	if err := w.skip(entry.Rel, err); err != nil {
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
