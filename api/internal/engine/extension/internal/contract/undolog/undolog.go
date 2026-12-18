package undolog

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Journal struct {
	extension domain.ExtensionID
	mu        sync.Mutex
	seen      map[string]struct{}
	undo      []func(ctx context.Context) error
}

func New(
	extension domain.ExtensionID,
) *Journal {
	return &Journal{extension: extension, seen: map[string]struct{}{}}
}

func (j *Journal) Has(
	slot string,
) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	_, known := j.seen[slot]
	return known
}

func (j *Journal) Note(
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

func (j *Journal) Rollback(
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
