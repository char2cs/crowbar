package thread

import "context"

type Answerer interface {
	Answer(
		ctx context.Context,
		threadID string,
		choiceID string,
		optionIDs []string,
		reason string,
		content []byte,
	) error
	AnswerTerminalWait(
		ctx context.Context,
		threadID string,
		answerID string,
	) error
}
