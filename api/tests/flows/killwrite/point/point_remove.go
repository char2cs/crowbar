package point

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"

	"github.com/google/uuid"
)

const spacePathFmt = "/v1/spaces/%s"

var ErrHalfDeleted = errors.New("killwrite: a delete left some of its subject behind")

func deleteSpace() world.Point {
	return world.Point{
		Name: PointDeleteSpace,
		Seed: func(
			ctx context.Context,
			w *world.World,
		) (
			world.Scenario,
			error,
		) {
			scenario, err := w.PlainSpace(ctx)
			if err != nil {
				return world.Scenario{}, err
			}
			scenario.Thread = uuid.NewString()
			if err = w.CreateThread(ctx, scenario.Space, scenario.Thread, ""); err != nil {
				return world.Scenario{}, err
			}
			return w.Remember(ctx, scenario)
		},
		Fire: func(
			ctx context.Context,
			w *world.World,
			scenario world.Scenario,
		) error {
			return w.Session.Send(ctx, http.MethodDelete, fmt.Sprintf(spacePathFmt, scenario.Space), nil, nil)
		},
		Applied: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) bool {
			return !snap.HasSpace(scenario.Space)
		},
		Intact: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) error {
			if snap.HasSpace(scenario.Space) && !hasThread(scenario, snap) {
				return fmt.Errorf("space %s lost thread %s: %w", scenario.Space, scenario.Thread, ErrHalfDeleted)
			}
			return nil
		},
	}
}

func deleteRepo() world.Point {
	return world.Point{
		Name: PointDeleteRepo,
		Seed: seedWorktree,
		Fire: func(
			ctx context.Context,
			w *world.World,
			scenario world.Scenario,
		) error {
			return w.Act(ctx, scenario.Space, world.FolderAction(world.ActionRemove, scenario.Repo))
		},
		Applied: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) bool {
			return !hasFolder(snap, scenario.Repo)
		},
		Intact: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) error {
			repo, worktree := hasFolder(snap, scenario.Repo), hasFolder(snap, scenario.Worktree)
			if repo != worktree {
				return fmt.Errorf("repo %t, worktree %t: %w", repo, worktree, ErrHalfDeleted)
			}
			return nil
		},
	}
}

func discard() world.Point {
	return world.Point{
		Name: PointDiscard,
		Seed: seedWorktree,
		Fire: func(
			ctx context.Context,
			w *world.World,
			scenario world.Scenario,
		) error {
			return w.Act(ctx, scenario.Space, world.FolderAction(world.ActionDiscard, scenario.Worktree))
		},
		Applied: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) bool {
			return !hasFolder(snap, scenario.Worktree)
		},
		Intact: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) error {
			if !hasFolder(snap, scenario.Repo) {
				return fmt.Errorf("repo %s: %w", scenario.Repo, snapshot.ErrLost)
			}
			return nil
		},
	}
}

func seedWorktree(
	ctx context.Context,
	w *world.World,
) (
	world.Scenario,
	error,
) {
	scenario, err := w.WorktreeSpace(ctx)
	if err != nil {
		return world.Scenario{}, err
	}
	return w.Remember(ctx, scenario)
}

func hasFolder(
	snap snapshot.Snapshot,
	id string,
) bool {
	_, found := snap.Folder(id)
	return found
}
