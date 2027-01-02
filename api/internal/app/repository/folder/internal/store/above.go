package store

import (
	"context"
	"fmt"

	aggregatepkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func (s Store) Above(
	ctx context.Context,
	space string,
	id string,
) (
	climbed tree.Tree,
	err error,
) {
	aggregate := aggregatepkg.NewAggregate(space)
	seen := map[string]struct{}{}
	for wanted := fresh(seen, id); len(wanted) > 0; {
		folders, placements, readErr := s.named(ctx, space, wanted)
		if readErr != nil {
			return tree.Tree{}, fmt.Errorf("folder store: above %s: %w", id, readErr)
		}
		aggregate.Folders = append(aggregate.Folders, folders...)
		aggregate.Threads = append(aggregate.Threads, placements...)
		wanted = fresh(seen, namedBy(folders, placements)...)
	}
	if climbed, err = aggregate.Tree(); err != nil {
		return tree.Tree{}, fmt.Errorf("folder store: above %s: %w", id, err)
	}
	return climbed, nil
}

func (s Store) named(
	ctx context.Context,
	space string,
	ids []string,
) (
	folders []record.FolderRecord,
	placements []record.PlacementRecord,
	err error,
) {
	read := s.db.WithContext(ctx)
	err = read.Where("space = ? AND (id IN ? OR for_thread IN ?)", space, ids, ids).Find(&folders).Error
	if err != nil {
		return nil, nil, fmt.Errorf("folders: %w", err)
	}
	if err = read.Where("space = ? AND thread IN ?", space, ids).Find(&placements).Error; err != nil {
		return nil, nil, fmt.Errorf("placements: %w", err)
	}
	return folders, placements, nil
}

func namedBy(
	folders []record.FolderRecord,
	placements []record.PlacementRecord,
) (
	ids []string,
) {
	for _, row := range folders {
		ids = append(ids, row.Parent, row.ForThread)
	}
	for _, row := range placements {
		ids = append(ids, row.Folder, row.ParentThread)
	}
	return ids
}

func fresh(
	seen map[string]struct{},
	ids ...string,
) (
	unseen []string,
) {
	for _, id := range ids {
		if _, known := seen[id]; id != "" && !known {
			unseen = append(unseen, id)
		}
		seen[id] = struct{}{}
	}
	return unseen
}
