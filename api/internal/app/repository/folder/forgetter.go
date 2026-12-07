package folder

import (
	"context"
)

type Forgetter interface {
	Forget(
		ctx context.Context,
		space string,
	) error
}
