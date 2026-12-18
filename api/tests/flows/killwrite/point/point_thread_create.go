package point

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"

	"github.com/google/uuid"
)

const (
	threadPathFmt = "/v1/spaces/%s/threads/%s"
)

func hasThread(
	scenario world.Scenario,
	snap snapshot.Snapshot,
) bool {
	_, found := snap.Thread(scenario.Thread)
	return found
}

func newThread() world.Point {
	return world.Point{
		Name: PointNewThread,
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
			return w.Remember(ctx, scenario)
		},
		Fire: func(
			ctx context.Context,
			w *world.World,
			scenario world.Scenario,
		) error {
			return w.CreateThread(ctx, scenario.Space, scenario.Thread, "")
		},
		Applied: hasThread,
		Intact:  oneNewThread,
	}
}

func newOwnedThread() world.Point {
	return world.Point{
		Name: PointNewOwnedThread,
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
			return w.Remember(ctx, scenario)
		},
		Fire: func(
			ctx context.Context,
			w *world.World,
			scenario world.Scenario,
		) error {
			return w.StartBranch(ctx, scenario.Space, scenario.Repo, scenario.Thread)
		},
		Applied: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) bool {
			return len(snap.Threads) > scenario.Threads
		},
		Intact: oneNewThread,
	}
}

func oneNewThread(
	scenario world.Scenario,
	snap snapshot.Snapshot,
) error {
	if len(snap.Threads) > scenario.Threads+1 {
		return fmt.Errorf("%d threads for one new thread: %w", len(snap.Threads)-scenario.Threads, snapshot.ErrDuplicate)
	}
	return nil
}
