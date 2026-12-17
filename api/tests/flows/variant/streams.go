package variant

import "context"

type Streams interface {
	Subscribe(scope string) error
	Reopen(ctx context.Context) error
}
