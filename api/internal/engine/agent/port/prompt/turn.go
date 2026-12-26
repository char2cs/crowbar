package prompt

type Turn interface {
	SessionPersists() string
	AnswerEndsAtAction() bool
	OpensTurn(
		kind string,
	) bool
}
