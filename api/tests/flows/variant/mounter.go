package variant

import "context"

type Mounter interface {
	Mount(ctx context.Context, dir string) (release func(ctx context.Context) error, err error)
}
