package roster

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type resolver struct {
	threads Threads
	spaces  Spaces
}

func NewResolver(
	threads Threads,
	spaces Spaces,
) file.Locator {
	return &resolver{threads: threads, spaces: spaces}
}

func (r *resolver) Locate(
	ctx context.Context,
	id string,
) (
	at file.Location,
	err error,
) {
	cwd, err := r.threads.Cwd(ctx, id)
	if err == nil {
		return file.Location{Thread: true, Root: cwd}, nil
	}
	if problem.CodeOf(err) != problem.NotFound {
		return file.Location{}, fmt.Errorf("stream: locate thread %s: %w", id, err)
	}
	root, err := r.spaces.Root(ctx, id)
	if err != nil {
		return file.Location{}, fmt.Errorf("stream: locate space %s: %w", id, err)
	}
	return file.Location{Root: root}, nil
}
