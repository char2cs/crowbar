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
	folder string,
) error {
	w.Thread = uuid.NewString()
	body := map[string]string{idKey: w.Thread, surfaceKey: surfaceChat, promptKey: killPrompt}
	if folder != "" {
		body[folderIDKey] = folder
	}
	return w.session.send(ctx, http.MethodPost, fmt.Sprintf(threadsPathFmt, w.Space), body, nil)
}

func hasThread(
	w *World,
	snap Snapshot,
) bool {
	_, found := snap.Thread(w.Thread)
	return found
}

func newThread() Point {
	return Point{
		Name:    PointNewThread,
		Seed:    func(ctx context.Context, w *World) error { return w.plainSpace(ctx) },
		Fire:    func(ctx context.Context, w *World) error { return w.createThread(ctx, "") },
		Applied: hasThread,
		Intact:  anyState,
	}
}

func newOwnedThread() Point {
	return Point{
		Name: PointNewOwnedThread,
		Seed: func(ctx context.Context, w *World) error {
			if err := w.repoSpace(ctx); err != nil {
				return err
			}
			return w.remember(ctx)
		},
		Fire:    func(ctx context.Context, w *World) error { return w.act(ctx, newBranchAction(w.Repo)) },
		Applied: func(w *World, snap Snapshot) bool { return len(snap.Threads) > w.knownThreads },
		Intact: func(w *World, snap Snapshot) error {
			if len(snap.Threads) > w.knownThreads+1 {
				return fmt.Errorf("%d threads for one new thread: %w", len(snap.Threads)-w.knownThreads, ErrDuplicate)
			}
			return nil
		},
	}
}
