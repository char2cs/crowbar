package stage

import "context"

type BoundaryHook func(ctx context.Context, done, total int) error
