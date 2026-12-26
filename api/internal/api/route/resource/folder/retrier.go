package folder

import "context"

type Retrier interface {
	Retry(
		ctx context.Context,
		space string,
		folder string,
	) error
}
