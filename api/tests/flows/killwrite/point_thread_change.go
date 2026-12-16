package killwrite

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

const (
	foldersPathFmt   = "/v1/spaces/%s/folders"
	placementPathFmt = "/v1/spaces/%s/threads/%s/placement"
	parentKey        = "parentId"
	indexKey         = "index"
	requestKey       = "requestId"
	folderSource     = "source"
	folderTarget     = "target"
)

var ErrHalfMoved = errors.New("killwrite: a thread sits neither where it was nor where it went")

func deletePending() Point {
	return Point{
		Name: PointDeletePending,
		Seed: func(ctx context.Context, w *World) error { return w.worktreeSpace(ctx) },
		Fire: func(ctx context.Context, w *World) error {
			return w.session.send(ctx, http.MethodDelete, fmt.Sprintf(threadPathFmt, w.Space, w.Thread), nil, nil)
		},
		Applied: func(w *World, snap Snapshot) bool { return !hasThread(w, snap) },
		Intact:  anyState,
	}
}

func threadMove() Point {
	return Point{
		Name: PointThreadMove,
		Seed: seedMove,
		Fire: func(ctx context.Context, w *World) error {
			body := map[string]any{parentKey: w.Target, indexKey: 0, requestKey: uuid.NewString()}
			return w.session.send(ctx, http.MethodPatch, fmt.Sprintf(placementPathFmt, w.Space, w.Thread), body, nil)
		},
		Applied: func(w *World, snap Snapshot) bool {
			placement, found := snap.Thread(w.Thread)
			return found && placement.Folder == w.Target
		},
		Intact: func(w *World, snap Snapshot) error {
			placement, found := snap.Thread(w.Thread)
			if !found {
				return fmt.Errorf("thread %s: %w", w.Thread, ErrNoThread)
			}
			if placement.Folder != w.Source && placement.Folder != w.Target {
				return fmt.Errorf("thread %s in %s: %w", w.Thread, placement.Folder, ErrHalfMoved)
			}
			return nil
		},
	}
}

func seedMove(
	ctx context.Context,
	w *World,
) (
	err error,
) {
	if err = w.plainSpace(ctx); err != nil {
		return err
	}
	w.Source, w.Target = folderSource, folderTarget
	for _, id := range []string{w.Source, w.Target} {
		body := map[string]string{idKey: id, nameKey: id}
		if err = w.session.send(ctx, http.MethodPost, fmt.Sprintf(foldersPathFmt, w.Space), body, nil); err != nil {
			return fmt.Errorf("seed move: %w", err)
		}
	}
	return w.createThread(ctx, w.Source)
}
