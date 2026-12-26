package retrial

import "context"

type Retry interface {
	Run(
		ctx context.Context,
		space string,
		id string,
	) error
}
