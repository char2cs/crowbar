package thread

import "context"

type Answers interface {
	Answer(
		ctx context.Context,
		req AnswerRequest,
	) error
	AnswerTerminalWait(
		ctx context.Context,
		id string,
		answerID string,
	) error
}
