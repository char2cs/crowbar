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

func deletePending() world.Point {
	return world.Point{
		Name: PointDeletePending,
		Seed: func(
			ctx context.Context,
			w *world.World,
		) (
			world.Scenario,
			error,
		) {
			scenario, err := w.RepoSpace(ctx)
			if err != nil {
				return world.Scenario{}, err
			}
			scenario.Thread = uuid.NewString()
			if err = w.CreateThread(ctx, scenario.Space, scenario.Thread, scenario.Repo); err != nil {
				return world.Scenario{}, err
			}
			return w.Pending(ctx, scenario)
		},
		Fire: func(
			ctx context.Context,
			w *world.World,
			scenario world.Scenario,
		) error {
			return w.Session.Send(ctx, http.MethodDelete, fmt.Sprintf(threadPathFmt, scenario.Space, scenario.Thread), nil, nil)
		},
		Applied: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) bool {
			return !hasThread(scenario, snap)
		},
		Intact: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) error {
			if _, recorded := snap.Record(scenario.Thread); recorded != hasThread(scenario, snap) {
				return fmt.Errorf("thread %s record %t, placement %t: %w", scenario.Thread, recorded, hasThread(scenario, snap), ErrHalfDeleted)
			}
			return nil
		},
	}
}

func threadMove() world.Point {
	return world.Point{
		Name: PointThreadMove,
		Seed: seedMove,
		Fire: func(
			ctx context.Context,
			w *world.World,
			scenario world.Scenario,
		) error {
			body := map[string]any{parentKey: scenario.Target, indexKey: 0, requestKey: uuid.NewString()}
			return w.Session.Send(ctx, http.MethodPatch, fmt.Sprintf(placementPathFmt, scenario.Space, scenario.Thread), body, nil)
		},
		Applied: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) bool {
			placement, found := snap.Thread(scenario.Thread)
			return found && placement.Folder == scenario.Target
		},
		Intact: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) error {
			placement, found := snap.Thread(scenario.Thread)
			if !found {
				return fmt.Errorf("thread %s: %w", scenario.Thread, world.ErrNoThread)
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
	w *world.World,
) (
	world.Scenario,
	error,
) {
	scenario, err := w.PlainSpace(ctx)
	if err != nil {
		return world.Scenario{}, err
	}
	scenario.Source, scenario.Target = folderSource, folderTarget
	for _, id := range []string{scenario.Source, scenario.Target} {
		body := map[string]string{world.IdKey: id, world.NameKey: id}
		if err = w.Session.Send(ctx, http.MethodPost, fmt.Sprintf(foldersPathFmt, scenario.Space), body, nil); err != nil {
			return world.Scenario{}, fmt.Errorf("seed move: %w", err)
		}
	}
	scenario.Thread = uuid.NewString()
	if err = w.CreateThread(ctx, scenario.Space, scenario.Thread, scenario.Source); err != nil {
		return world.Scenario{}, err
	}
	return w.Remember(ctx, scenario)
}
