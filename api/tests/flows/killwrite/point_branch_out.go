package killwrite

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

const (
	promptPathFmt   = "/v1/spaces/%s/threads/%s/prompts"
	textKey         = "text"
	clientRequest   = "clientRequestId"
	providerKey     = "provider"
	providerClaude  = "claude"
	branchOutPrompt = "branch out"
)

func branchOut() Point {
	return Point{
		Name: PointBranchOut,
		Seed: func(ctx context.Context, w *World) error {
			if err := w.worktreeSpace(ctx); err != nil {
				return err
			}
			return w.remember(ctx)
		},
		Fire: func(ctx context.Context, w *World) error {
			body := map[string]string{
				textKey:       branchOutPrompt,
				clientRequest: uuid.NewString(),
				providerKey:   providerClaude,
			}
			return w.session.send(ctx, http.MethodPost, fmt.Sprintf(promptPathFmt, w.Space, w.Thread), body, nil)
		},
		Applied: func(w *World, snap Snapshot) bool { return snap.OwnedFolders(gitExtension) > w.knownFolders },
		Intact: func(w *World, snap Snapshot) error {
			if snap.OwnedFolders(gitExtension) > w.knownFolders+1 {
				return fmt.Errorf("worktrees %d, was %d: %w", snap.OwnedFolders(gitExtension), w.knownFolders, ErrDuplicate)
			}
			if !hasThread(w, snap) {
				return fmt.Errorf("thread %s: %w", w.Thread, ErrNoThread)
			}
			return nil
		},
	}
}
