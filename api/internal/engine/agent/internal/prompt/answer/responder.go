package answer

import "context"

type Responder interface {
	Answer(
		ctx context.Context,
		threadID string,
		choiceID string,
		optionIDs []string,
		reason string,
		content []byte,
	) error
}
