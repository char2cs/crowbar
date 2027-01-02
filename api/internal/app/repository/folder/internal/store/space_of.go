package store

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	recordpkg "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

var (
	ErrUnknownFolder = problem.New(problem.NotFound, "folder store: no such folder")
	ErrUnknownThread = problem.New(problem.NotFound, "folder store: thread has no placement")
)

func (s Store) SpaceOfFolder(
	ctx context.Context,
	id string,
) (
	space string,
	err error,
) {
	var record recordpkg.FolderRecord
	err = s.db.WithContext(ctx).Select("space").Where("id = ?", id).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", fmt.Errorf("folder store: space of folder %s: %w", id, ErrUnknownFolder)
	}
	if err != nil {
		return "", fmt.Errorf("folder store: space of folder %s: %w", id, err)
	}
	return record.Space, nil
}

func (s Store) FolderOfThread(
	ctx context.Context,
	thread domainthread.ID,
) (
	found string,
	err error,
) {
	var record recordpkg.PlacementRecord
	err = s.db.WithContext(ctx).Select("folder").Where("thread = ?", thread.String()).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", fmt.Errorf("folder store: folder of thread %s: %w", thread, ErrUnknownThread)
	}
	if err != nil {
		return "", fmt.Errorf("folder store: folder of thread %s: %w", thread, err)
	}
	return record.Folder, nil
}

func (s Store) FoldersOfThreads(
	ctx context.Context,
	space string,
) (
	found map[domainthread.ID]string,
	err error,
) {
	var rows []recordpkg.PlacementRecord
	err = s.db.WithContext(ctx).Select("thread", "folder").Where("space = ?", space).Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("folder store: folders of the threads of %s: %w", space, err)
	}
	found = make(map[domainthread.ID]string, len(rows))
	for _, row := range rows {
		found[domainthread.ID(row.Thread)] = row.Folder
	}
	return found, nil
}

func (s Store) PlacementOf(
	ctx context.Context,
	space string,
	thread domainthread.ID,
) (
	at folder.Placement,
	found bool,
	err error,
) {
	var rows []recordpkg.PlacementRecord
	err = s.db.WithContext(ctx).Where("thread = ? AND space = ?", thread.String(), space).Limit(1).Find(&rows).Error
	if err != nil {
		return folder.Placement{}, false, fmt.Errorf("folder store: placement of thread %s: %w", thread, err)
	}
	if len(rows) == 0 {
		return folder.Placement{}, false, nil
	}
	return rows[0].Placement(), true, nil
}

func (s Store) SpaceOfThread(
	ctx context.Context,
	thread domainthread.ID,
) (
	space string,
	err error,
) {
	var record recordpkg.PlacementRecord
	err = s.db.WithContext(ctx).Select("space").Where("thread = ?", thread.String()).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", fmt.Errorf("folder store: space of thread %s: %w", thread, ErrUnknownThread)
	}
	if err != nil {
		return "", fmt.Errorf("folder store: space of thread %s: %w", thread, err)
	}
	return record.Space, nil
}
