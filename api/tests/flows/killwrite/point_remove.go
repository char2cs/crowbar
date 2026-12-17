package killwrite

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

const spacePathFmt = "/v1/spaces/%s"

var ErrHalfDeleted = errors.New("killwrite: a delete left some of its subject behind")

func deleteSpace() Point {
	return Point{
		Name: PointDeleteSpace,
		Seed: func(
			ctx context.Context,
			w *World,
		) (
			Scenario,
			error,
		) {
			scenario, err := w.plainSpace(ctx)
			if err != nil {
				return Scenario{}, err
			}
			scenario.Thread = uuid.NewString()
			if err = w.createThread(ctx, scenario.Space, scenario.Thread, ""); err != nil {
				return Scenario{}, err
			}
			return w.remember(ctx, scenario)
		},
		Fire: func(
			ctx context.Context,
			w *World,
			scenario Scenario,
		) error {
			return w.session.send(ctx, http.MethodDelete, fmt.Sprintf(spacePathFmt, scenario.Space), nil, nil)
		},
		Applied: func(
			scenario Scenario,
			snap Snapshot,
		) bool {
			return !snap.HasSpace(scenario.Space)
		},
		Intact: func(
			scenario Scenario,
			snap Snapshot,
		) error {
			if snap.HasSpace(scenario.Space) && !hasThread(scenario, snap) {
				return fmt.Errorf("space %s lost thread %s: %w", scenario.Space, scenario.Thread, ErrHalfDeleted)
			}
			return nil
		},
	}
}

func deleteRepo() Point {
	return Point{
		Name: PointDeleteRepo,
		Seed: seedWorktree,
		Fire: func(
			ctx context.Context,
			w *World,
			scenario Scenario,
		) error {
			return w.act(ctx, scenario.Space, folderAction(actionRemove, scenario.Repo))
		},
		Applied: func(
			scenario Scenario,
			snap Snapshot,
		) bool {
			return !hasFolder(snap, scenario.Repo)
		},
		Intact: func(
			scenario Scenario,
			snap Snapshot,
		) error {
			repo, worktree := hasFolder(snap, scenario.Repo), hasFolder(snap, scenario.Worktree)
			if repo != worktree {
				return fmt.Errorf("repo %t, worktree %t: %w", repo, worktree, ErrHalfDeleted)
			}
			return nil
		},
	}
}

func discard() Point {
	return Point{
		Name: PointDiscard,
		Seed: seedWorktree,
		Fire: func(
			ctx context.Context,
			w *World,
			scenario Scenario,
		) error {
			return w.act(ctx, scenario.Space, folderAction(actionDiscard, scenario.Worktree))
		},
		Applied: func(
			scenario Scenario,
			snap Snapshot,
		) bool {
			return !hasFolder(snap, scenario.Worktree)
		},
		Intact: func(
			scenario Scenario,
			snap Snapshot,
		) error {
			if !hasFolder(snap, scenario.Repo) {
				return fmt.Errorf("repo %s: %w", scenario.Repo, ErrLost)
			}
			return nil
		},
	}
}

func seedWorktree(
	ctx context.Context,
	w *World,
) (
	Scenario,
	error,
) {
	scenario, err := w.worktreeSpace(ctx)
	if err != nil {
		return Scenario{}, err
	}
	return w.remember(ctx, scenario)
}

func hasFolder(
	snap Snapshot,
	id string,
) bool {
	_, found := snap.Folder(id)
	return found
}
