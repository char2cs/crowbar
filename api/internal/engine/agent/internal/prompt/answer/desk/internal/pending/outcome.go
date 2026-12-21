package pending

import "context"

type Outcome interface {
	Await(
		ctx context.Context,
		askID string,
	) (
		stdout []byte,
		err error,
	)
	Answer(
		ctx context.Context,
		threadID string,
		choiceID string,
		stdout []byte,
		optionIDs []string,
	) error
}
