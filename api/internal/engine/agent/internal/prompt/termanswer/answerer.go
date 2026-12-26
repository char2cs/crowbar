package termanswer

import "context"

type Answerer interface {
	Answer(
		ctx context.Context,
		threadID string,
		answerID string,
	) error
}
