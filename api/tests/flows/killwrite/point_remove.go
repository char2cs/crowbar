package killwrite

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

const spacePathFmt = "/v1/spaces/%s"

var ErrHalfDeleted = errors.New("killwrite: a delete left some of its subject behind")

func deleteSpace() Point {
	return Point{
		Name: PointDeleteSpace,
		Seed: func(ctx context.Context, w *World) error {
			if err := w.plainSpace(ctx); err != nil {
				return err
			}
			return w.createThread(ctx, "")
		},
		Fire: func(ctx context.Context, w *World) error {
			return w.session.send(ctx, http.MethodDelete, fmt.Sprintf(spacePathFmt, w.Space), nil, nil)
		},
		Applied: func(w *World, snap Snapshot) bool { return !snap.HasSpace(w.Space) },
		Intact: func(w *World, snap Snapshot) error {
			if snap.HasSpace(w.Space) && !hasThread(w, snap) {
				return fmt.Errorf("space %s lost thread %s: %w", w.Space, w.Thread, ErrHalfDeleted)
			}
			return nil
		},
	}
}

func deleteRepo() Point {
	return Point{
		Name: PointDeleteRepo,
		Seed: func(ctx context.Context, w *World) error { return w.worktreeSpace(ctx) },
		Fire: func(ctx context.Context, w *World) error {
			return w.act(ctx, folderAction(actionRemove, w.Repo))
		},
		Applied: func(w *World, snap Snapshot) bool {
			_, found := snap.Folder(w.Repo)
			return !found
		},
		Intact: func(w *World, snap Snapshot) error {
			_, repo := snap.Folder(w.Repo)
			_, worktree := snap.Folder(w.Worktree)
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
		Seed: func(ctx context.Context, w *World) error { return w.worktreeSpace(ctx) },
		Fire: func(ctx context.Context, w *World) error {
			return w.act(ctx, folderAction(actionDiscard, w.Worktree))
		},
		Applied: func(w *World, snap Snapshot) bool {
			_, found := snap.Folder(w.Worktree)
			return !found
		},
		Intact: anyState,
	}
}
