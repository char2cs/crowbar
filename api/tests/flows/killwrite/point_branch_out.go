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
		Acks: func(error) bool { return false },
		Seed: func(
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
		},
		Fire: func(
			ctx context.Context,
			w *World,
			scenario Scenario,
		) error {
			body := map[string]string{
				textKey:       branchOutPrompt,
				clientRequest: uuid.NewString(),
				providerKey:   providerClaude,
			}
			return w.session.send(ctx, http.MethodPost, fmt.Sprintf(promptPathFmt, scenario.Space, scenario.Thread), body, nil)
		},
		Applied: func(
			scenario Scenario,
			snap Snapshot,
		) bool {
			return snap.OwnedFolders(gitExtension) > scenario.Worktrees
		},
		Intact: func(
			scenario Scenario,
			snap Snapshot,
		) error {
			if snap.OwnedFolders(gitExtension) > scenario.Worktrees+1 {
				return fmt.Errorf("worktrees %d, was %d: %w", snap.OwnedFolders(gitExtension), scenario.Worktrees, ErrDuplicate)
			}
			if !hasThread(scenario, snap) {
				return fmt.Errorf("thread %s: %w", scenario.Thread, ErrNoThread)
			}
			return nil
		},
	}
}
