package orphan

import "context"

type Sweeper interface {
	Sweep(ctx context.Context) (err error)
}
