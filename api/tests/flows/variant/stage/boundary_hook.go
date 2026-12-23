package stage

import "context"

type BoundaryHook func(ctx context.Context, done int, total int) error
