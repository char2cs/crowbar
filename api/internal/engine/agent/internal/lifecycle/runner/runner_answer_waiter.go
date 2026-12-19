package runner

import (
	"context"
)

type AnswerWaiter interface {
	Await(
		ctx context.Context,
		askID string,
	) (
		stdout []byte,
		err error,
	)
}
