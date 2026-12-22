package lsp

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
)

type releases struct {
	locator     file.Locator
	diagnostics Diagnostics

	mu   sync.Mutex
	held map[string]string
}

func NewReleases(
	locator file.Locator,
	diagnostics Diagnostics,
) refcount.Resource {
	return &releases{locator: locator, diagnostics: diagnostics, held: map[string]string{}}
}

func (r *releases) Start(
	ctx context.Context,
	id string,
) error {
	at, err := r.locator.Locate(ctx, id)
	if err != nil {
		return fmt.Errorf("stream: lsp %s: %w", id, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.held[id] = at.Root
	return nil
}

func (r *releases) Stop(
	ctx context.Context,
	id string,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cwd, held := r.held[id]
	delete(r.held, id)
	if !held || slices.Contains(slices.Collect(maps.Values(r.held)), cwd) {
		return
	}
	r.diagnostics.Release(ctx, cwd)
}
