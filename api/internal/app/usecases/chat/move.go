package chat

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func (u *Usecase) RequestMove(ctx context.Context, chatID string, m ledger.Move) (bool, error) {
	return u.runners.RequestMove(ctx, chatID, m)
}

func (u *Usecase) CancelMove(ctx context.Context, chatID, reason string) error {
	return u.runners.CancelMove(ctx, chatID, reason)
}

func (u *Usecase) ExecuteMove(
	ctx context.Context, chatID string, apply func(context.Context, ledger.Move) (ledger.Move, error),
) (ledger.Move, bool, error) {
	return u.runners.ExecuteMove(ctx, chatID, apply)
}

func (u *Usecase) MovesWaiting(ctx context.Context) ([]string, error) {
	return u.runners.MovesWaiting(ctx)
}

func (u *Usecase) RunIn(ctx context.Context, chatID, workspaceID string) error {
	if _, err := u.chats.RunIn(ctx, chatID, workspaceID); err != nil {
		return fmt.Errorf("agent: run in %s: %w", workspaceID, err)
	}
	return nil
}

func (u *Usecase) MoveSite(ctx context.Context, workspaceID string) (dir, projectID, repoID string, _ error) {
	return u.runners.MoveSite(ctx, workspaceID)
}

func (u *Usecase) DiscardWorkspace(ctx context.Context, workspaceID string) error {
	return u.worktree.DiscardChildWorkspace(ctx, workspaceID)
}
