package killwrite

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

const (
	threadsPathFmt  = "/v1/spaces/%s/threads"
	threadPathFmt   = "/v1/spaces/%s/threads/%s"
	idKey           = "id"
	folderIDKey     = "folder"
	footersKey      = "footers"
	footerExtKey    = "ext"
	footerSubmitKey = "submit"
	footerValuesKey = "values"
	footerNewThread = "git.new-thread"
	whereKey        = "where"
	whereNew        = "new-branch"
	branchName      = "killwrite-branch"
)

func hasThread(
	scenario Scenario,
	snap Snapshot,
) bool {
	_, found := snap.Thread(scenario.Thread)
	return found
}

func newThread() Point {
	return Point{
		Name: PointNewThread,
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
			return w.remember(ctx, scenario)
		},
		Fire: func(
			ctx context.Context,
			w *World,
			scenario Scenario,
		) error {
			return w.createThread(ctx, scenario.Space, scenario.Thread, "")
		},
		Applied: hasThread,
		Intact:  oneNewThread,
	}
}

func newOwnedThread() Point {
	return Point{
		Name: PointNewOwnedThread,
		Seed: func(
			ctx context.Context,
			w *World,
		) (
			Scenario,
			error,
		) {
			scenario, err := w.repoSpace(ctx)
			if err != nil {
				return Scenario{}, err
			}
			scenario.Thread = uuid.NewString()
			return w.remember(ctx, scenario)
		},
		Fire: func(
			ctx context.Context,
			w *World,
			scenario Scenario,
		) error {
			return w.startBranch(ctx, scenario.Space, scenario.Repo, scenario.Thread)
		},
		Applied: func(
			scenario Scenario,
			snap Snapshot,
		) bool {
			return len(snap.Threads) > scenario.Threads
		},
		Intact: oneNewThread,
	}
}

func oneNewThread(
	scenario Scenario,
	snap Snapshot,
) error {
	if len(snap.Threads) > scenario.Threads+1 {
		return fmt.Errorf("%d threads for one new thread: %w", len(snap.Threads)-scenario.Threads, ErrDuplicate)
	}
	return nil
}
