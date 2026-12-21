package controlling

import "context"

type Retrier interface {
	Run(
		ctx context.Context,
		space string,
		id string,
	) error
}
