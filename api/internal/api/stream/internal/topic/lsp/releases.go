package lsp

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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
	started, held := r.held[id]
	if !held {
		return
	}
	current := r.cwdOf(ctx, id)
	delete(r.held, id)
	used := r.used(ctx)
	for _, cwd := range slices.Compact([]string{started, current}) {
		r.releaseUnused(ctx, cwd, used)
	}
}

func (r *releases) used(
	ctx context.Context,
) (
	cwds []string,
) {
	for id := range r.held {
		cwds = append(cwds, r.cwdOf(ctx, id))
	}
	return cwds
}

func (r *releases) cwdOf(
	ctx context.Context,
	id string,
) (
	cwd string,
) {
	at, err := r.locator.Locate(ctx, id)
	if err == nil {
		return at.Root
	}
	if problem.CodeOf(err) != problem.NotFound {
		slog.WarnContext(ctx, "stream: lsp release", "id", id, "err", err)
	}
	return r.held[id]
}

func (r *releases) releaseUnused(
	ctx context.Context,
	cwd string,
	used []string,
) {
	if slices.Contains(used, cwd) {
		return
	}
	r.diagnostics.Release(ctx, cwd)
}
