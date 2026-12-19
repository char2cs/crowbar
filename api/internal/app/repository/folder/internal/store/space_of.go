package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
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
	var record FolderRecord
	err = s.db.WithContext(ctx).Select("space").Where("id = ?", id).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", fmt.Errorf("folder store: space of folder %s: %w", id, ErrUnknownFolder)
	}
	if err != nil {
		return "", fmt.Errorf("folder store: space of folder %s: %w", id, err)
	}
	return record.Space, nil
}

func (s Store) SpaceOfThread(
	ctx context.Context,
	thread thread.ID,
) (
	space string,
	err error,
) {
	var record PlacementRecord
	err = s.db.WithContext(ctx).Select("space").Where("thread = ?", thread.String()).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", fmt.Errorf("folder store: space of thread %s: %w", thread, ErrUnknownThread)
	}
	if err != nil {
		return "", fmt.Errorf("folder store: space of thread %s: %w", thread, err)
	}
	return record.Space, nil
}
