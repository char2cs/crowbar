package failure

import (
	"context"
)

type Failer interface {
	Run(
		ctx context.Context,
		id string,
		attempt int,
		cause error,
	) error
}
