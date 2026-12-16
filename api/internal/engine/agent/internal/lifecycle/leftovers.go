package lifecycle

import "context"

type Leftovers interface {
	Sweep(ctx context.Context) error
}
