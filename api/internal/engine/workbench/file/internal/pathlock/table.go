package pathlock

import (
	"context"
	"slices"
	"sync"
)

type Table struct {
	mu     sync.Mutex
	queued []*claim
}

func New() *Table {
	return &Table{}
}

func (t *Table) File(
	ctx context.Context,
	paths ...string,
) (
	release func(),
	err error,
) {
	return t.acquire(ctx, newClaim(paths))
}

func (t *Table) Tree(
	ctx context.Context,
	paths ...string,
) (
	release func(),
	err error,
) {
	wanted := newClaim(paths)
	wanted.subtree = true
	return t.acquire(ctx, wanted)
}

func (t *Table) acquire(
	ctx context.Context,
	wanted *claim,
) (
	release func(),
	err error,
) {
	release = func() { t.drop(wanted) }
	t.enqueue(wanted)
	if wanted.isGranted() {
		return release, nil
	}
	select {
	case <-wanted.granted:
	case <-ctx.Done():
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, err
	}
	return release, nil
}

func (t *Table) enqueue(
	wanted *claim,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.queued = append(t.queued, wanted)
	t.grant()
}

func (t *Table) drop(
	done *claim,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.queued = slices.DeleteFunc(t.queued, func(c *claim) bool { return c == done })
	t.grant()
}

func (t *Table) grant() {
	for i, waiting := range t.queued {
		isBlocked := waiting.isGranted() || slices.ContainsFunc(t.queued[:i], waiting.conflicts)
		if !isBlocked {
			close(waiting.granted)
		}
	}
}
