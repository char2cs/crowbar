package newthread

import "context"

type SubmitPuller interface {
	Entry(
		ctx context.Context,
		in PullInput,
	) (
		CreateFooter,
		error,
	)
}
