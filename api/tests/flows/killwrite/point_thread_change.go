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
		Seed: func(ctx context.Context, w *World) (Scenario, error) {
			scenario, err := w.repoSpace(ctx)
			if err != nil {
				return Scenario{}, err
			}
			scenario.Thread = uuid.NewString()
			return scenario, w.createThread(ctx, scenario.Space, scenario.Thread, scenario.Repo)
		},
		Fire: func(ctx context.Context, w *World, scenario Scenario) error {
			return w.session.send(ctx, http.MethodDelete, fmt.Sprintf(threadPathFmt, scenario.Space, scenario.Thread), nil, nil)
		},
		Applied: func(scenario Scenario, snap Snapshot) bool { return !hasThread(scenario, snap) },
		Intact:  anyState,
	}
}

func threadMove() Point {
	return Point{
		Name: PointThreadMove,
		Seed: seedMove,
		Fire: func(ctx context.Context, w *World, scenario Scenario) error {
			body := map[string]any{parentKey: scenario.Target, indexKey: 0, requestKey: uuid.NewString()}
			return w.session.send(ctx, http.MethodPatch, fmt.Sprintf(placementPathFmt, scenario.Space, scenario.Thread), body, nil)
		},
		Applied: func(scenario Scenario, snap Snapshot) bool {
			placement, found := snap.Thread(scenario.Thread)
			return found && placement.Folder == scenario.Target
		},
		Intact: func(scenario Scenario, snap Snapshot) error {
			placement, found := snap.Thread(scenario.Thread)
			if !found {
				return fmt.Errorf("thread %s: %w", scenario.Thread, ErrNoThread)
			}
			if placement.Folder != scenario.Source && placement.Folder != scenario.Target {
				return fmt.Errorf("thread %s in %s: %w", scenario.Thread, placement.Folder, ErrHalfMoved)
			}
			return nil
		},
	}
}

func seedMove(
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
	scenario.Source, scenario.Target = folderSource, folderTarget
	for _, id := range []string{scenario.Source, scenario.Target} {
		body := map[string]string{idKey: id, nameKey: id}
		if err = w.session.send(ctx, http.MethodPost, fmt.Sprintf(foldersPathFmt, scenario.Space), body, nil); err != nil {
			return Scenario{}, fmt.Errorf("seed move: %w", err)
		}
	}
	scenario.Thread = uuid.NewString()
	return scenario, w.createThread(ctx, scenario.Space, scenario.Thread, scenario.Source)
}
