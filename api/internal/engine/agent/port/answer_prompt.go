package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const MaxAnswerPayload = 128 << 10

type AnswerPrompt struct {
	ChoiceID string
	ChatID   string
	RunnerID string
	Event    string
	Raw      []byte
	Keys     model.AnswerCapability
}
