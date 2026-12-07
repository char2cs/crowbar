package fault

import "context"

type Handler interface {
	Inject(ctx context.Context, on string) error
}
