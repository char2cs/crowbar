package lease

import "context"

type Handle interface {
	Release(ctx context.Context) (err error)
}
