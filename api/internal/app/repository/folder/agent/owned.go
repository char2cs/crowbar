package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
)

type Owned struct {
	repo *folder.Repository
}

func NewOwned(
	repo *folder.Repository,
) *Owned {
	return &Owned{repo: repo}
}

func (o *Owned) FolderID(
	ctx context.Context,
	owner extension.ID,
	space string,
	key domainfolder.Key,
) (
	id string,
	err error,
) {
	held, err := o.repo.Lookup().OfSpace(ctx, space)
	if err != nil {
		return "", fmt.Errorf("folder repository: folder of %s: %w", key, err)
	}
	stored, found := held.Tree.Owned(domainfolder.ExtensionOwner(owner), key)
	if !found {
		return "", fmt.Errorf("folder repository: folder of %s: %w", key, folder.ErrUnknownFolder)
	}
	return stored.ID, nil
}

func (o *Owned) TargetID(
	ctx context.Context,
	owner extension.ID,
	space string,
	key domainfolder.Key,
) (
	id string,
	err error,
) {
	held, err := o.repo.Lookup().OfSpace(ctx, space)
	if err != nil {
		return "", fmt.Errorf("folder repository: target of %s: %w", key, err)
	}
	extensionOwner := domainfolder.ExtensionOwner(owner)
	if stored, found := held.Tree.Owned(extensionOwner, key); found {
		return stored.ID, nil
	}
	return owned.ReservedID(extensionOwner, space, key), nil
}

func (o *Owned) KeyOf(
	ctx context.Context,
	folderID string,
) (
	key domainfolder.Key,
	err error,
) {
	held, err := o.repo.Lookup().OfFolder(ctx, folderID)
	if err != nil {
		return "", fmt.Errorf("folder repository: key of %s: %w", folderID, err)
	}
	stored, found := held.Tree.Folder(folderID)
	if !found {
		return "", fmt.Errorf("folder repository: key of %s: %w", folderID, folder.ErrUnknownFolder)
	}
	return domainfolder.Key(stored.OwnerKey), nil
}
