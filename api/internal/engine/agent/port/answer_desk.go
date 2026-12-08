package port

type AnswerDesk interface {
	Hold(
		prompt AnswerPrompt,
	)
}
