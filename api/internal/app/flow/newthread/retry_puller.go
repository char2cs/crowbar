package newthread

import (
	"context"
)

type RetryPuller interface {
	Entry(
		ctx context.Context,
		in PullInput,
	) (
		CreateFooter,
		error,
	)
}
