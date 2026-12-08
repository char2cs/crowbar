package wacogo

import "context"

type releasable interface {
	release(ctx context.Context) error
}
