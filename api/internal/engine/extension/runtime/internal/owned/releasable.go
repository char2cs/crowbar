package owned

import "context"

type releasable interface {
	release(ctx context.Context) error
}
