package model

type AnswerDecision struct {
	Key string

	Answers map[string]any

	Reason string

	Content []byte

	Picked []string
}
