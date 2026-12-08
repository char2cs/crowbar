package contract

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type storageJournal struct {
	extension domain.ExtensionID
	mu        sync.Mutex
	seen      map[string]struct{}
	undo      []func(ctx context.Context) error
}

func newStorageJournal(
	extension domain.ExtensionID,
) *storageJournal {
	return &storageJournal{extension: extension, seen: map[string]struct{}{}}
}

func (j *storageJournal) has(
	slot string,
) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	_, known := j.seen[slot]
	return known
}

func (j *storageJournal) note(
	slot string,
	undo func(ctx context.Context) error,
) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if _, known := j.seen[slot]; known {
		return
	}
	j.seen[slot] = struct{}{}
	j.undo = append(j.undo, undo)
}

func (j *storageJournal) rollback(
	ctx context.Context,
) (
	err error,
) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for i := len(j.undo) - 1; i >= 0; i-- {
		err = errors.Join(err, j.undo[i](ctx))
	}
	return err
}
