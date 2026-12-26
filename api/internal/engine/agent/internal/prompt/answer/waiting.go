package answer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

type Waiting interface {
	Pending(
		choiceID string,
		threadID string,
	) (
		prompt answer.Prompt,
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
