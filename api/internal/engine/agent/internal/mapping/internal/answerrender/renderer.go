package answerrender

import "errors"

var (
	ErrNotAnswerable = errors.New("agents: provider declares no answer channel for this event")

	ErrUnsupportedDecision = errors.New("agents: provider cannot express this decision")

	ErrMalformedAnswer = errors.New("agents: rendered answer is not valid JSON")
)

type Renderer struct {
	Answerer
	Denier
}
