package location

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Resolver interface {
	Locate(
		ctx context.Context,
		id string,
	) (
		at Location,
		err error,
	)
}

type resolver struct {
	threads Threads
	spaces  Spaces
}

func NewResolver(
	threads Threads,
	spaces Spaces,
) Resolver {
	return &resolver{threads: threads, spaces: spaces}
}

func (r *resolver) Locate(
	ctx context.Context,
	id string,
) (
	at Location,
	err error,
) {
	cwd, err := r.threads.Cwd(ctx, id)
	if err == nil {
		return Location{Thread: true, Root: cwd}, nil
	}
	if problem.CodeOf(err) != problem.NotFound {
		return Location{}, fmt.Errorf("stream: locate thread %s: %w", id, err)
	}
	root, err := r.spaces.Root(ctx, id)
	if err != nil {
		return Location{}, fmt.Errorf("stream: locate space %s: %w", id, err)
	}
	return Location{Root: root}, nil
}
