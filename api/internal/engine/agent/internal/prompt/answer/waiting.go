package answer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Waiting interface {
	Pending(
		choiceID string,
		threadID string,
	) (
		prompt port.AnswerPrompt,
		waiting bool,
	)
	Answer(
		ctx context.Context,
		threadID string,
		choiceID string,
		stdout []byte,
		optionIDs []string,
	) error
}
