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
	rows    Rows
}

func NewResolver(
	threads Threads,
	spaces Spaces,
	rows Rows,
) file.Locator {
	return &resolver{threads: threads, spaces: spaces, rows: rows}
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
	if err == nil {
		return file.Location{Root: root}, nil
	}
	if problem.CodeOf(err) != problem.NotFound {
		return file.Location{}, fmt.Errorf("stream: locate space %s: %w", id, err)
	}
	return r.row(ctx, id)
}

func (r *resolver) row(
	ctx context.Context,
	id string,
) (
	at file.Location,
	err error,
) {
	found, err := r.rows.RowPlace(ctx, id)
	if err != nil {
		return file.Location{}, fmt.Errorf("stream: locate row %s: %w", id, err)
	}
	return file.Location{Row: true, Root: found.Root}, nil
}
