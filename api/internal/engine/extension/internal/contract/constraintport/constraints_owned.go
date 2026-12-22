package constraintport

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

const notOwned = "folder %s is not owned by %s"

func OwnedFolders(
	ctx context.Context,
	folders extensionfolder.Lister,
	owner extension.ID,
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

func OwnedFolder(
	ctx context.Context,
	folders extensionfolder.Lister,
	owner extension.ID,
	spaceID string,
	id string,
) (
	found folder.Folder,
	err error,
) {
	owned, err := OwnedFolders(ctx, folders, owner, spaceID)
	if err != nil {
		return folder.Folder{}, err
	}
	for _, candidate := range owned {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return folder.Folder{}, fault.Invalid{Reason: fmt.Sprintf(notOwned, id, owner)}
}
