package answerrender

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"

type Answerer interface {
	AnswerCapability(
		canonical string,
	) (
		answer.Capability,
		bool,
	)
	RenderAnswer(
		canonical string,
		raw []byte,
		decision answer.Decision,
	) (
		[]byte,
		error,
	)
	EndsAtAction() bool
}
