package killwrite

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

const (
	threadsPathFmt = "/v1/spaces/%s/threads"
	threadPathFmt  = "/v1/spaces/%s/threads/%s"
	idKey          = "id"
	surfaceKey     = "surface"
	surfaceChat    = "chat"
	promptKey      = "prompt"
	folderIDKey    = "folder"
	killPrompt     = "kill write"
)

func (w *World) createThread(
	ctx context.Context,
	space string,
	thread string,
	folder string,
) error {
	body := map[string]string{idKey: thread, surfaceKey: surfaceChat, promptKey: killPrompt}
	if folder != "" {
		body[folderIDKey] = folder
	}
	return w.session.send(ctx, http.MethodPost, fmt.Sprintf(threadsPathFmt, space), body, nil)
}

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
		Seed: func(ctx context.Context, w *World) (Scenario, error) {
			scenario, err := w.plainSpace(ctx)
			if err != nil {
				return Scenario{}, err
			}
			scenario.Thread = uuid.NewString()
			return w.remember(ctx, scenario)
		},
		Fire: func(ctx context.Context, w *World, scenario Scenario) error {
			return w.createThread(ctx, scenario.Space, scenario.Thread, "")
		},
		Applied: hasThread,
		Intact: func(scenario Scenario, snap Snapshot) error {
			if len(snap.Threads) > scenario.Threads+1 {
				return fmt.Errorf("%d threads for one new thread: %w", len(snap.Threads)-scenario.Threads, ErrDuplicate)
			}
			return nil
		},
	}
}

func newOwnedThread() Point {
	return Point{
		Name: PointNewOwnedThread,
		Seed: func(ctx context.Context, w *World) (Scenario, error) {
			scenario, err := w.repoSpace(ctx)
			if err != nil {
				return Scenario{}, err
			}
			return w.remember(ctx, scenario)
		},
		Fire: func(ctx context.Context, w *World, scenario Scenario) error {
			return w.act(ctx, scenario.Space, newBranchAction(scenario.Repo))
		},
		Applied: func(scenario Scenario, snap Snapshot) bool { return len(snap.Threads) > scenario.Threads },
		Intact: func(scenario Scenario, snap Snapshot) error {
			if len(snap.Threads) > scenario.Threads+1 {
				return fmt.Errorf("%d threads for one new thread: %w", len(snap.Threads)-scenario.Threads, ErrDuplicate)
			}
			return nil
		},
	}
}
