package pending

import "github.com/char2cs/crowbar/api/internal/engine/agent/port"

type Intake interface {
	Hold(
		prompt port.AnswerPrompt,
	)
	Holds(
		askID string,
	) bool
	Pending(
		choiceID string,
		threadID string,
	) (
		prompt port.AnswerPrompt,
		waiting bool,
	)
}
