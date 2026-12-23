package agent

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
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
	held, err := t.look.OfThread(ctx, thread)
	if errors.Is(err, store.ErrUnknownThread) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("folder repository: folder of %s: %w", thread, err)
	}
	placed, _ := held.Tree.Placement(thread)
	return placed.Folder, nil
}

func (t *Folders) OwnerOf(
	ctx context.Context,
	thread domainthread.ID,
) (
	owner extension.ID,
	err error,
) {
	held, err := t.look.OfThread(ctx, thread)
	if errors.Is(err, store.ErrUnknownThread) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("folder repository: owner of %s: %w", thread, err)
	}
	placed, _ := held.Tree.Placement(thread)
	nearest, found := place.NearestOwnedFolder(held.Tree, placed.Folder)
	if !found {
		return "", nil
	}
	return extension.ID(nearest.Owner().String()), nil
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
	held, err := t.look.OfSpace(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("folder repository: threads in %s: %w", key, err)
	}
	stored, found := held.Tree.Owned(domainfolder.ExtensionOwner(owner), key)
	if !found {
		return nil, fmt.Errorf("folder repository: threads in %s: %w", key, store.ErrUnknownFolder)
	}
	placements := held.Tree.Placements()
	for thread, placed := range placements {
		if placed.Folder == stored.ID {
			threads = append(threads, thread)
		}
	}
	slices.SortFunc(threads, byOrder(placements))
	return threads, nil
}

func byOrder(
	placements map[domainthread.ID]domainfolder.Placement,
) func(
	a domainthread.ID,
	b domainthread.ID,
) int {
	return func(
		a domainthread.ID,
		b domainthread.ID,
	) int {
		return cmp.Or(placements[a].Order-placements[b].Order, strings.Compare(a.String(), b.String()))
	}
}
