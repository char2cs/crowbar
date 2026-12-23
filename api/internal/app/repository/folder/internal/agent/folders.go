package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Folders struct {
	look store.Lookup
}

func NewFolders(
	look store.Lookup,
) *Folders {
	return &Folders{look: look}
}

func (t *Folders) FolderOf(
	ctx context.Context,
	thread domainthread.ID,
) (
	folderID string,
	err error,
) {
	folderID, err = t.look.FolderOfThread(ctx, thread)
	if errors.Is(err, store.ErrUnknownThread) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("folder repository: folder of %s: %w", thread, err)
	}
	return folderID, nil
}

func (t *Folders) ThreadsIn(
	ctx context.Context,
	owner extension.ID,
	space string,
	key domainfolder.Key,
) (
	threads []domainthread.ID,
	err error,
) {
	stored, found, err := t.look.OwnedFolder(ctx, space, domainfolder.ExtensionOwner(owner), key)
	if err != nil {
		return nil, fmt.Errorf("folder repository: threads in %s: %w", key, err)
	}
	if !found {
		return nil, fmt.Errorf("folder repository: threads in %s: %w", key, store.ErrUnknownFolder)
	}
	threads, err = t.look.PlacedIn(ctx, space, stored.ID)
	if err != nil {
		return nil, fmt.Errorf("folder repository: threads in %s: %w", key, err)
	}
	if len(threads) == 0 {
		return nil, nil
	}
	return threads, nil
}
