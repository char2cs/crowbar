package variant

import "context"

type Build func(ctx context.Context, guest string, out string) (string, error)
