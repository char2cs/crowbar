package reconcile

import (
	"context"
)

type Leftovers interface {
	Sweep(ctx context.Context) error
}
