package folder

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type ThreadFolders struct {
	repo *Repository
}

func NewThreadFolders(
	repo *Repository,
) *ThreadFolders {
	return &ThreadFolders{repo: repo}
}

func (t *ThreadFolders) FolderOf(
	ctx context.Context,
	thread domain.ThreadID,
) (
	folderID string,
	err error,
) {
	held, err := t.repo.lookup().ofThread(ctx, thread)
	if errors.Is(err, ErrUnknownThread) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("folder repository: folder of %s: %w", thread, err)
	}
	placed, _ := held.Tree.Placement(thread)
	return placed.Folder, nil
}

func (t *ThreadFolders) ThreadsIn(
	ctx context.Context,
	owner domain.ExtensionID,
	space string,
	key domainfolder.Key,
) (
	threads []domain.ThreadID,
	err error,
) {
	held, err := t.repo.rows.Get(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("folder repository: threads in %s: %w", key, err)
	}
	stored, found := held.Tree.Owned(domainfolder.ExtensionOwner(owner), key)
	if !found {
		return nil, fmt.Errorf("folder repository: threads in %s: %w", key, ErrUnknownFolder)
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
	placements map[domain.ThreadID]domainfolder.Placement,
) func(
	a domain.ThreadID,
	b domain.ThreadID,
) int {
	return func(
		a domain.ThreadID,
		b domain.ThreadID,
	) int {
		return cmp.Or(placements[a].Order-placements[b].Order, strings.Compare(a.String(), b.String()))
	}
}
