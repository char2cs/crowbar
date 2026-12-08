package port

type TurnTraits interface {
	SessionPersists() string
	AnswerEndsAtAction() bool
	OpensTurn(
		kind string,
	) bool
}
