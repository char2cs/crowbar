package removal

import "context"

type Deleter interface {
	Delete(
		ctx context.Context,
		space string,
	) error
}
