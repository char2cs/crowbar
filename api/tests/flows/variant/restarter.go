package variant

import "context"

type Restarter interface {
	Restart(ctx context.Context) error
}
