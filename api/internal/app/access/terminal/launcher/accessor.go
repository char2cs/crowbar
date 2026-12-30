package launcher

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type accessor struct {
	engine    SessionCreator
	placement Placement
}

func New(
	engine SessionCreator,
	placement Placement,
) Launcher {
	return accessor{engine: engine, placement: placement}
}

func (l accessor) CreateForThread(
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
	owner := terminal.Owner{SpaceID: place.SpaceID, ThreadID: threadID, FolderID: place.FolderID}
	return l.engine.Create(ctx, owner, place.Cwd, profileID)
}

func (l accessor) CreateForSpace(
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
	owner := terminal.Owner{SpaceID: spaceID}
	return l.engine.Create(ctx, owner, root, profileID)
}

func (l accessor) CreateForRow(
	ctx context.Context,
	folderID string,
	profileID string,
) (
	sessionID string,
	err error,
) {
	place, err := l.placement.RowPlace(ctx, folderID)
	if err != nil {
		return "", fmt.Errorf("access: terminal: row place: %w", err)
	}
	owner := terminal.Owner{SpaceID: place.SpaceID, FolderID: place.FolderID}
	return l.engine.Create(ctx, owner, place.Cwd, profileID)
}
