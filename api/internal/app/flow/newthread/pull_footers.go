package newthread

import "context"

type PullFooters interface {
	Footer(
		ctx context.Context,
		in PullInput,
	) (
		PullAnswer,
		error,
	)
}
