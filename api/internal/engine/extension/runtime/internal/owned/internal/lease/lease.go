package lease

import "context"

type Handle interface {
	Release(ctx context.Context) (err error)
}

type Ledger interface {
	Track(handle Handle)
	Forget(handle Handle)
}
