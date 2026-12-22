package port

type AnswerDesk interface {
	Hold(
		prompt AnswerPrompt,
	) (
		keep func(),
		withdraw func(),
	)
}
