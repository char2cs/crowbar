package terminal

import (
	"context"
	"fmt"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type launcherAccess struct {
	engine    SessionCreator
	placement Placement
}

func NewLauncher(
	engine SessionCreator,
	placement Placement,
) Launcher {
	return launcherAccess{engine: engine, placement: placement}
}

func (l launcherAccess) CreateForThread(
	ctx context.Context,
	threadID string,
	profileID string,
) (
	sessionID string,
	err error,
) {
	place, err := l.placement.ThreadPlace(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("access: terminal: thread place: %w", err)
	}
	owner := domainterminal.Owner{SpaceID: place.SpaceID, ThreadID: threadID, FolderID: place.FolderID}
	return l.engine.Create(ctx, owner, place.Cwd, profileID)
}

func (l launcherAccess) CreateForSpace(
	ctx context.Context,
	spaceID string,
	profileID string,
) (
	sessionID string,
	err error,
) {
	root, err := l.placement.SpaceRoot(ctx, spaceID)
	if err != nil {
		return "", fmt.Errorf("access: terminal: space root: %w", err)
	}
	owner := domainterminal.Owner{SpaceID: spaceID}
	return l.engine.Create(ctx, owner, root, profileID)
}
