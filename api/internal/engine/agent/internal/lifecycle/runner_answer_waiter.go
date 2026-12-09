package lifecycle

import "context"

type RunnerAnswerWaiter interface {
	Await(
		ctx context.Context,
		askID string,
	) (
		stdout []byte,
		err error,
	)
}
