package agent

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Folders struct {
	repo *folder.Repository
}

func NewFolders(
	repo *folder.Repository,
) *Folders {
	return &Folders{repo: repo}
}

func (t *Folders) FolderOf(
	ctx context.Context,
	thread domainthread.ID,
) (
	folderID string,
	err error,
) {
	held, err := t.repo.Lookup().OfThread(ctx, thread)
	if errors.Is(err, folder.ErrUnknownThread) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("folder repository: folder of %s: %w", thread, err)
	}
	placed, _ := held.Tree.Placement(thread)
	return placed.Folder, nil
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
	held, err := t.repo.Lookup().OfSpace(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("folder repository: threads in %s: %w", key, err)
	}
	stored, found := held.Tree.Owned(domainfolder.ExtensionOwner(owner), key)
	if !found {
		return nil, fmt.Errorf("folder repository: threads in %s: %w", key, folder.ErrUnknownFolder)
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
