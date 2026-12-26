package recoverer

import (
	"context"
)

type Recoverer interface {
	Recover(
		ctx context.Context,
	) error
}
