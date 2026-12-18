package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

const notOwned = "folder %s is not owned by %s"

func ownedFolders(
	ctx context.Context,
	folders extensionfolder.FolderLister,
	owner domain.ExtensionID,
	spaceID string,
) (
	owned []folder.Folder,
	err error,
) {
	owned, err = folders.List(ctx, owner, spaceID)
	if err != nil {
		return nil, fmt.Errorf("contract: list folders of %s: %w", owner, err)
	}
	return owned, nil
}

func ownedFolder(
	ctx context.Context,
	folders extensionfolder.FolderLister,
	owner domain.ExtensionID,
	spaceID string,
	id string,
) (
	found folder.Folder,
	err error,
) {
	owned, err := ownedFolders(ctx, folders, owner, spaceID)
	if err != nil {
		return folder.Folder{}, err
	}
	for _, candidate := range owned {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return folder.Folder{}, model.Invalid{Reason: fmt.Sprintf(notOwned, id, owner)}
}
