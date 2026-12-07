package watch

import "context"

type tracker interface {
	created(ctx context.Context, path string)
	removed(path string)
}
