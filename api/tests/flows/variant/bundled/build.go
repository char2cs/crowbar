package bundled

import "context"

type Build func(ctx context.Context, guest, out string) (string, error)
